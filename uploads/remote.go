package uploads

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

const (
	maxRedirects   = 3
	maxRemoteURL   = 4096
	remoteDeadline = 10 * time.Second
)

var (
	reservedIPv4 = addressPrefixes(
		"0.0.0.0/8", "10.0.0.0/8", "100.64.0.0/10", "127.0.0.0/8",
		"168.63.129.16/32", // Azure WireServer.
		"169.254.0.0/16", "172.16.0.0/12", "192.0.0.0/24", "192.0.2.0/24",
		"192.31.196.0/24", "192.52.193.0/24", "192.88.99.0/24", "192.168.0.0/16",
		"192.175.48.0/24", "198.18.0.0/15", "198.51.100.0/24", "203.0.113.0/24",
		"224.0.0.0/3",
	)
	globalIPv6   = netip.MustParsePrefix("2000::/3")
	reservedIPv6 = addressPrefixes(
		"2001::/23", "2001:db8::/32", "2002::/16", "2620:4f:8000::/48", "3fff::/20",
	)

	imageTransport = &http.Transport{
		// An unset proxy disables environment proxies. Each request opens a
		// newly vetted connection, including requests after redirects.
		DialContext:            dialPublic(net.DefaultResolver.LookupNetIP, (&net.Dialer{Timeout: 3 * time.Second}).DialContext),
		DisableCompression:     true,
		DisableKeepAlives:      true,
		TLSHandshakeTimeout:    3 * time.Second,
		ResponseHeaderTimeout:  4 * time.Second,
		MaxResponseHeaderBytes: 32 << 10,
	}
)

type lookupIP func(ctx context.Context, network, host string) ([]netip.Addr, error)
type dialAddress func(ctx context.Context, network, address string) (net.Conn, error)

func downloadImage(ctx context.Context, source string) ([]byte, error) {
	target, err := url.Parse(source)
	if err != nil || !validRemoteURL(target) {
		return nil, ErrDownload
	}

	ctx, cancel := context.WithTimeout(ctx, remoteDeadline)
	defer cancel()

	response, err := httpclient.Transport(imageTransport).
		CheckRedirect(redirectPolicy).
		Stream(ctx, http.MethodGet, target.String())
	if err != nil {
		return nil, ErrDownload
	}
	defer response.Body.Close()

	return readRemote(response)
}

func readRemote(response *http.Response) ([]byte, error) {
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, ErrDownload
	}
	if response.ContentLength > maxImageBytes {
		return nil, ErrTooLarge
	}
	data, err := readImage(response.Body)
	if err != nil && !errors.Is(err, ErrTooLarge) {
		return nil, ErrDownload
	}
	return data, err
}

func redirectPolicy(next *http.Request, via []*http.Request) error {
	if len(via) > maxRedirects || !validRemoteURL(next.URL) {
		return ErrDownload
	}
	if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && next.URL.Scheme != "https" {
		return ErrDownload
	}
	// A source URL may contain a signed query string. The next host never
	// needs that URL in a Referer header.
	next.Header.Del("Referer")
	return nil
}

func validRemoteURL(target *url.URL) bool {
	if target == nil || target.Opaque != "" || target.User != nil || len(target.String()) > maxRemoteURL {
		return false
	}

	var port string
	switch target.Scheme {
	case "http":
		port = "80"
	case "https":
		port = "443"
	default:
		return false
	}
	if actual := target.Port(); actual != "" && actual != port {
		return false
	}
	return validRemoteHost(target.Hostname())
}

func validRemoteHost(host string) bool {
	if addr, err := netip.ParseAddr(host); err == nil {
		return publicIP(addr)
	}
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	return strings.Contains(host, ".") && !strings.ContainsAny(host, "%:/\\") &&
		!strings.HasSuffix(host, ".localhost") && !strings.HasSuffix(host, ".local") &&
		!strings.HasSuffix(host, ".internal") && !strings.HasSuffix(host, ".home.arpa")
}

func dialPublic(lookup lookupIP, dial dialAddress) dialAddress {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(address)
		if err != nil || (port != "80" && port != "443") || !validRemoteHost(host) {
			return nil, ErrDownload
		}

		addresses, err := resolvePublic(ctx, host, lookup)
		if err != nil {
			return nil, err
		}

		// Use only the returned IP literals. There is no second resolution
		// between validation and connection, and TLS still checks the URL host.
		for _, ip := range addresses {
			conn, err := dial(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
		}
		return nil, ErrDownload
	}
}

func resolvePublic(ctx context.Context, host string, lookup lookupIP) ([]netip.Addr, error) {
	if literal, err := netip.ParseAddr(host); err == nil {
		if !publicIP(literal) {
			return nil, ErrDownload
		}
		return []netip.Addr{literal}, nil
	}

	host = strings.TrimSuffix(host, ".") + "."
	addresses, err := lookup(ctx, "ip", host)
	if err != nil || len(addresses) == 0 {
		return nil, ErrDownload
	}
	// Reject the entire answer if a DNS record resolves to a blocked IP.
	for _, addr := range addresses {
		if !publicIP(addr) {
			return nil, ErrDownload
		}
	}
	return addresses, nil
}

// This excludes IANA special-purpose v4 networks and IPv6 addresses outside
// the global unicast allocation, as well as special-purpose ranges within it.
func publicIP(addr netip.Addr) bool {
	if !addr.IsValid() || addr.Zone() != "" || addr.Is4In6() {
		return false
	}

	reserved := reservedIPv4
	if addr.Is6() {
		if !globalIPv6.Contains(addr) {
			return false
		}
		reserved = reservedIPv6
	}
	for _, rangePrefix := range reserved {
		if rangePrefix.Contains(addr) {
			return false
		}
	}
	return true
}

func addressPrefixes(values ...string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefixes = append(prefixes, netip.MustParsePrefix(value))
	}
	return prefixes
}
