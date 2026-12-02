package uploads

import (
	"context"
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"testing"
)

func TestValidRemoteURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"public https", "https://images.example.org/cover.png", true},
		{"public ipv4", "https://8.8.8.8/cover.png", true},
		{"private ipv4", "http://127.0.0.1/image.png", false},
		{"private ipv6", "http://[::1]/image.png", false},
		{"userinfo", "https://user:pass@images.example.org/image.png", false},
		{"non standard port", "https://images.example.org:8443/image.png", false},
		{"file scheme", "file:///etc/passwd", false},
		{"localhost", "http://localhost/image.png", false},
		{"single label", "http://metadata/image.png", false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			target, err := url.Parse(test.url)
			if err != nil {
				t.Fatal(err)
			}
			if got := validRemoteURL(target); got != test.want {
				t.Fatalf("validRemoteURL(%q) = %v, want %v", test.url, got, test.want)
			}
		})
	}
}

func TestPublicIPRejectsReservedRanges(t *testing.T) {
	tests := []struct {
		ip   string
		want bool
	}{
		{"8.8.8.8", true},
		{"10.0.0.1", false},
		{"169.254.169.254", false},
		{"192.168.1.1", false},
		{"2001:4860:4860::8888", true},
		{"fd00::1", false},
		{"::ffff:8.8.8.8", false},
	}
	for _, test := range tests {
		t.Run(test.ip, func(t *testing.T) {
			ip := netip.MustParseAddr(test.ip)
			if got := publicIP(ip); got != test.want {
				t.Fatalf("publicIP(%s) = %v, want %v", ip, got, test.want)
			}
		})
	}
}

func TestResolvePublicRejectsMixedDNSAnswer(t *testing.T) {
	_, err := resolvePublic(context.Background(), "images.example.org", func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("8.8.8.8"), netip.MustParseAddr("127.0.0.1")}, nil
	})
	if !errors.Is(err, ErrDownload) {
		t.Fatalf("resolvePublic error = %v, want ErrDownload", err)
	}
}

func TestRedirectPolicyRejectsPrivateTargetsAndHTTPSDowngrade(t *testing.T) {
	previous, err := http.NewRequest(http.MethodGet, "https://images.example.org/first", nil)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		next string
		want error
	}{
		{"private address", "https://127.0.0.1/metadata", ErrDownload},
		{"nonstandard port", "https://images.example.org:8443/cover", ErrDownload},
		{"safe public host", "https://cdn.example.net/cover", nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			next, err := http.NewRequest(http.MethodGet, test.next, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := redirectPolicy(next, []*http.Request{previous}); got != test.want {
				t.Fatalf("redirectPolicy() error = %v, want %v", got, test.want)
			}
		})
	}

	httpTarget, err := http.NewRequest(http.MethodGet, "http://images.example.net/cover", nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := redirectPolicy(httpTarget, []*http.Request{previous}); !errors.Is(got, ErrDownload) {
		t.Fatalf("HTTPS downgrade error = %v, want ErrDownload", got)
	}
}
