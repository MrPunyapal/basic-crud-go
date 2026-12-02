package uploads

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestDecodeImageAcceptsVerifiedPNG(t *testing.T) {
	var encoded bytes.Buffer
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.NRGBA{R: 220, G: 40, B: 60, A: 255})
	if err := png.Encode(&encoded, img); err != nil {
		t.Fatal(err)
	}

	got, err := decodeImage(encoded.Bytes())
	if err != nil {
		t.Fatalf("decodeImage(valid PNG) error = %v", err)
	}
	if got.extension != "png" {
		t.Errorf("extension = %q, want png", got.extension)
	}
}

func TestDecodeImageRejectsInvalidAndOversizedInputs(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"malformed raster", []byte("not an image"), ErrInvalid},
		{"too many pixels", pngHeader(4096, 4096), ErrTooLarge},
		{"side too large", pngHeader(4097, 1), ErrTooLarge},
		{"compressed input too large", bytes.Repeat([]byte{'x'}, maxImageBytes+1), ErrTooLarge},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := decodeImage(test.data)
			if err != test.want {
				t.Fatalf("decodeImage() error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestSanitizeContentStripsActiveMarkupAndUnsafeLinks(t *testing.T) {
	input := `<p>Safe <strong>formatting</strong></p><script>alert(1)</script><img src=x onerror="alert(2)"><a href="javascript:alert(3)" onclick="alert(4)">link</a>`
	got := SanitizeContent(input)
	for _, unsafe := range []string{"<script", "alert(", "onerror", "onclick", "javascript:"} {
		if strings.Contains(strings.ToLower(got), unsafe) {
			t.Errorf("sanitized content still contains %q: %s", unsafe, got)
		}
	}
	if !strings.Contains(got, "<p>") || !strings.Contains(got, "<strong>") {
		t.Errorf("safe rich-text formatting was removed: %s", got)
	}
}

// pngHeader returns a PNG stream with a valid IHDR and deliberately no image
// payload. DecodeConfig can inspect its declared dimensions without allocating
// a pixel buffer, so oversized dimensions can be rejected before Decode.
func pngHeader(width, height uint32) []byte {
	data := make([]byte, 8+4+4+13+4)
	copy(data[:8], []byte{137, 80, 78, 71, 13, 10, 26, 10})
	binary.BigEndian.PutUint32(data[8:12], 13)
	copy(data[12:16], "IHDR")
	binary.BigEndian.PutUint32(data[16:20], width)
	binary.BigEndian.PutUint32(data[20:24], height)
	data[24] = 8 // bit depth
	data[25] = 2 // truecolor RGB
	binary.BigEndian.PutUint32(data[29:33], crc32.ChecksumIEEE(data[12:29]))
	return data
}
