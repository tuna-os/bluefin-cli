package wallpaper

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func FuzzDecodeAndScale(f *testing.F) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 4))
	var pngData, jpegData bytes.Buffer
	if err := png.Encode(&pngData, src); err != nil {
		f.Fatalf("failed to encode png: %v", err)
	}
	if err := jpeg.Encode(&jpegData, src, nil); err != nil {
		f.Fatalf("failed to encode jpeg: %v", err)
	}
	seeds := [][]byte{pngData.Bytes(), jpegData.Bytes()}

	// The Go libraries cannot encode WebP, so these are 4x4 ImageMagick output:
	// one lossless (VP8L) and one lossy (VP8).
	for _, encoded := range []string{
		"UklGRiYAAABXRUJQVlA4TBoAAAAvA8AAAB8QU/XV//kPJ4FAgDBp0qSNiP7HCQ==",
		"UklGRlQAAABXRUJQVlA4IEgAAABwAwCdASoEAAQAAgA0JagCdGuA/gGEAfwD2/7sA/QAGBrNsAAA/vneRWKf/+oYInZ3//y2zOa5f/9xn/v2/lRBeDPvV53dgAA=",
	} {
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			f.Fatalf("failed to decode webp seed: %v", err)
		}
		seeds = append(seeds, data)
	}

	for _, seed := range seeds {
		f.Add(seed)
		f.Add(seed[:len(seed)/2])
		f.Add(seed[:len(seed)-1])
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		// A few header bytes can declare gigapixel dimensions, which would
		// exhaust the fuzz worker's memory rather than exercise the parsers.
		if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil &&
			int64(cfg.Width)*int64(cfg.Height) > 1<<20 {
			t.Skip("image too large to decode while fuzzing")
		}

		path := filepath.Join(t.TempDir(), "image")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatalf("failed to write temp file: %v", err)
		}

		img, err := DecodeAndScale(path, 8, 6)
		if err != nil {
			return
		}
		if img == nil {
			t.Fatal("DecodeAndScale returned a nil image without an error")
		}
		if want := image.Rect(0, 0, 8, 6); img.Bounds() != want {
			t.Fatalf("bounds = %v, want %v", img.Bounds(), want)
		}
	})
}
