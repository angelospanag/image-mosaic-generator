package imageio

import (
	"errors"
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func TestOutputPath(t *testing.T) {
	tests := []struct {
		target string
		want   string
	}{
		{"photos/beach.jpg", "out/beach_mosaic.jpg"},
		{"beach.JPEG", "out/beach_mosaic.JPEG"},
		{"/abs/path/scan.tiff", "out/scan_mosaic.tiff"},
		{"anim.gif", "out/anim_mosaic.png"},
		{"photo.webp", "out/photo_mosaic.png"},
		{"no-extension", "out/no-extension_mosaic.png"},
	}
	for _, tt := range tests {
		t.Run(tt.target, func(t *testing.T) {
			if got := OutputPath("out", tt.target); got != filepath.FromSlash(tt.want) {
				t.Errorf("OutputPath(%q) = %q, want %q", tt.target, got, tt.want)
			}
		})
	}
}

func TestSaveOpenRoundTrip(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for y := range 3 {
		for x := range 4 {
			src.SetRGBA(x, y, color.RGBA{R: uint8(x * 60), G: uint8(y * 80), B: 200, A: 255})
		}
	}

	// Lossless formats only, so pixels can be compared exactly.
	for _, ext := range []string{".png", ".bmp", ".tiff"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "nested", "img"+ext)
			if err := Save(path, src); err != nil {
				t.Fatalf("Save() error = %v", err)
			}
			got, err := Open(path)
			if err != nil {
				t.Fatalf("Open() error = %v", err)
			}
			if got.Bounds() != src.Bounds() {
				t.Fatalf("bounds = %v, want %v", got.Bounds(), src.Bounds())
			}
			for y := range 3 {
				for x := range 4 {
					if g, w := color.RGBAModel.Convert(got.At(x, y)), src.At(x, y); g != w {
						t.Errorf("pixel (%d,%d) = %v, want %v", x, y, g, w)
					}
				}
			}
		})
	}
}

func TestSaveJPEG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "img.jpg")
	if err := Save(path, image.NewRGBA(image.Rect(0, 0, 16, 16))); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if _, err := Open(path); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
}

func TestSaveUnsupported(t *testing.T) {
	err := Save(filepath.Join(t.TempDir(), "img.webp"), image.NewRGBA(image.Rect(0, 0, 1, 1)))
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Errorf("Save() error = %v, want %v", err, ErrUnsupportedFormat)
	}
}

func TestOpenNotAnImage(t *testing.T) {
	if _, err := Open("imageio.go"); !errors.Is(err, image.ErrFormat) {
		t.Errorf("Open() error = %v, want %v", err, image.ErrFormat)
	}
}
