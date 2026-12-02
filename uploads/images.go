package uploads

import (
	"bytes"
	"context"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"app/models"

	"github.com/microcosm-cc/bluemonday"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/web"
	_ "golang.org/x/image/bmp"
	_ "golang.org/x/image/webp"
)

const (
	maxImageBytes  = 5 << 20
	maxImageSide   = 4096
	maxImagePixels = 16_000_000
	filePrefix     = "posts/"
	urlPrefix      = "/storage/"
)

var (
	ErrInvalid  = errors.New("invalid image")
	ErrTooLarge = errors.New("image exceeds the size limit")
	ErrDownload = errors.New("image could not be downloaded")

	filenamePattern = regexp.MustCompile("^[a-zA-Z0-9]{40}[.](bmp|gif|jpg|png|webp)$")
	richText        = bluemonday.UGCPolicy()
)

var imageMIME = map[string]string{
	"bmp": "image/bmp", "gif": "image/gif", "jpg": "image/jpeg",
	"png": "image/png", "webp": "image/webp",
}

// Image holds a verified raster image before it is saved.
type Image struct {
	data      []byte
	extension string
}

// Prepare accepts a multipart upload or a public remote image URL. A local
// file takes priority when both are provided.
func Prepare(ctx context.Context, local *web.Upload, remote string) (*Image, error) {
	var data []byte
	var err error

	switch {
	case local != nil:
		if local.Size > maxImageBytes {
			return nil, ErrTooLarge
		}
		file, openErr := local.Open()
		if openErr != nil {
			return nil, openErr
		}
		defer file.Close()
		data, err = readImage(file)
	case strings.TrimSpace(remote) != "":
		data, err = downloadImage(ctx, strings.TrimSpace(remote))
	default:
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return decodeImage(data)
}

// Store writes the verified image on the public disk under a random key.
func (im *Image) Store(ctx context.Context) (string, error) {
	key := filePrefix + str.Random(40) + "." + im.extension
	if err := storage.Use("public").Put(ctx, key, im.data); err != nil {
		return "", err
	}
	return key, nil
}

// Delete removes only generated cover keys. It preserves the request's
// application context but lets rollback cleanup finish after a disconnect.
func Delete(ctx context.Context, key string) error {
	if _, ok := managedKey(key); !ok {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	return storage.Use("public").Delete(ctx, key)
}

// PublicURL returns a same-origin URL only for an application-managed cover.
func PublicURL(key string) string {
	if _, ok := managedKey(key); !ok {
		return ""
	}
	return urlPrefix + key
}

// Serve streams a managed cover belonging to an active post. The disk has
// no automatic mount because every public cover goes through this check.
func Serve(r *web.Request) *web.Response {
	key := filePrefix + r.PathValue("name")
	mime, ok := managedKey(key)
	if !ok {
		return web.Abort(http.StatusNotFound)
	}

	exists, err := models.QueryPost().WhereEq("image", key).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !exists {
		return web.Abort(http.StatusNotFound)
	}

	return web.DiskFile(storage.Use("public"), key).
		WithHeader("Content-Type", mime).
		WithHeader("X-Content-Type-Options", "nosniff").
		WithHeader("Cache-Control", "private, no-store")
}

// SanitizeContent preserves rich-text formatting and strips active markup
// and unsafe attributes before the HTML is stored.
func SanitizeContent(content string) string {
	return richText.Sanitize(content)
}

func managedKey(key string) (string, bool) {
	name, ok := strings.CutPrefix(key, filePrefix)
	if !ok || !filenamePattern.MatchString(name) {
		return "", false
	}
	_, extension, _ := strings.Cut(name, ".")
	return imageMIME[extension], true
}

func readImage(reader io.Reader) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(reader, maxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maxImageBytes {
		return nil, ErrTooLarge
	}
	return content, nil
}

func decodeImage(data []byte) (*Image, error) {
	if len(data) > maxImageBytes {
		return nil, ErrTooLarge
	}

	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, ErrInvalid
	}
	if cfg.Width > maxImageSide || cfg.Height > maxImageSide {
		return nil, ErrTooLarge
	}
	// Bound decoder allocation as well as compressed input size.
	if int64(cfg.Width)*int64(cfg.Height) > maxImagePixels {
		return nil, ErrTooLarge
	}

	if format == "jpeg" {
		format = "jpg"
	}
	if imageMIME[format] == "" {
		return nil, ErrInvalid
	}

	// The configuration reads headers only. Decode the pixels to reject
	// corrupted or fabricated image data carrying a recognizable header.
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		return nil, ErrInvalid
	}
	return &Image{data: data, extension: format}, nil
}
