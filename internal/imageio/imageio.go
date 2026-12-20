// Package imageio decodes and encodes the image formats the mosaic CLI supports.
//
// It reads JPEG, PNG, GIF, BMP, TIFF and WebP, and writes JPEG, PNG, BMP and
// TIFF. Anything it cannot write is saved as PNG instead.
package imageio

import (
	"bufio"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // register the GIF decoder
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/bmp"
	"golang.org/x/image/tiff"
	_ "golang.org/x/image/webp" // register the WebP decoder
)

// ErrUnsupportedFormat is returned by Save for an extension it cannot encode.
var ErrUnsupportedFormat = errors.New("unsupported output format")

const jpegQuality = 90

type encoder func(io.Writer, image.Image) error

var encoders = map[string]encoder{
	".jpg":  encodeJPEG,
	".jpeg": encodeJPEG,
	".png":  png.Encode,
	".bmp":  bmp.Encode,
	".tif":  encodeTIFF,
	".tiff": encodeTIFF,
}

func encodeJPEG(w io.Writer, img image.Image) error {
	return jpeg.Encode(w, img, &jpeg.Options{Quality: jpegQuality})
}

func encodeTIFF(w io.Writer, img image.Image) error {
	return tiff.Encode(w, img, nil)
}

// Open decodes the image at path, whatever its supported format.
func Open(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only: a close error loses nothing

	img, _, err := image.Decode(bufio.NewReader(f))
	if err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return img, nil
}

// OutputPath returns where the mosaic of target is written: dir/<name>_mosaic<ext>.
// The target's extension is kept when Save can encode it, and replaced by .png
// otherwise.
func OutputPath(dir, target string) string {
	ext := filepath.Ext(target)
	name := strings.TrimSuffix(filepath.Base(target), ext)
	if _, ok := encoders[strings.ToLower(ext)]; !ok {
		ext = ".png"
	}
	return filepath.Join(dir, name+"_mosaic"+ext)
}

// Save writes img to path in the format its extension names, creating the
// parent directory if needed.
func Save(path string, img image.Image) (err error) {
	ext := strings.ToLower(filepath.Ext(path))
	enc, ok := encoders[ext]
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnsupportedFormat, ext)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()

	w := bufio.NewWriter(f)
	if err := enc(w, img); err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	return w.Flush()
}
