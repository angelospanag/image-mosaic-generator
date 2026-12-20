package mosaic

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func solid(w, h int, c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: c}, image.Point{}, draw.Src)
	return img
}

var (
	red   = color.RGBA{R: 255, A: 255}
	green = color.RGBA{G: 255, A: 255}
	blue  = color.RGBA{B: 255, A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
	black = color.RGBA{A: 255}
)

func TestAverageColorSolid(t *testing.T) {
	tests := []struct {
		name string
		img  *image.RGBA
		want color.RGBA
	}{
		{"red", solid(100, 100, red), red},
		{"white", solid(50, 50, white), white},
		{"black", solid(10, 10, black), black},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := averageColor(tt.img); got != tt.want {
				t.Errorf("averageColor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAverageColorMixed(t *testing.T) {
	img := solid(10, 10, black)
	draw.Draw(img, image.Rect(0, 0, 5, 10), &image.Uniform{C: white}, image.Point{}, draw.Src)

	// Half white, half black: 127.5 rounds to 128.
	want := color.RGBA{R: 128, G: 128, B: 128, A: 255}
	if got := averageColor(img); got != want {
		t.Errorf("averageColor() = %v, want %v", got, want)
	}
}

func TestAverageColorSubImage(t *testing.T) {
	img := solid(10, 10, black)
	draw.Draw(img, image.Rect(5, 0, 10, 10), &image.Uniform{C: red}, image.Point{}, draw.Src)

	sub, ok := img.SubImage(image.Rect(5, 0, 10, 10)).(*image.RGBA)
	if !ok {
		t.Fatal("SubImage did not return *image.RGBA")
	}
	if got := averageColor(sub); got != red {
		t.Errorf("averageColor(sub) = %v, want %v", got, red)
	}
}

func TestNearest(t *testing.T) {
	palette := []color.RGBA{red, green, blue, white, black}
	tests := []struct {
		name string
		c    color.RGBA
		want int
	}{
		{"exact red", red, 0},
		{"dark red", color.RGBA{R: 200, G: 10, B: 10, A: 255}, 0},
		{"mostly green", color.RGBA{R: 30, G: 220, B: 40, A: 255}, 1},
		{"navy", color.RGBA{B: 140, A: 255}, 2},
		{"light grey", color.RGBA{R: 230, G: 230, B: 230, A: 255}, 3},
		{"dark grey", color.RGBA{R: 30, G: 30, B: 30, A: 255}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := nearest(palette, tt.c); got != tt.want {
				t.Errorf("nearest(%v) = %d, want %d", tt.c, got, tt.want)
			}
		})
	}
}

func TestNearestTieGoesToFirst(t *testing.T) {
	palette := []color.RGBA{{R: 10, A: 255}, {R: 30, A: 255}}
	if got := nearest(palette, color.RGBA{R: 20, A: 255}); got != 0 {
		t.Errorf("nearest() = %d, want 0", got)
	}
}

func TestDropAlpha(t *testing.T) {
	gold := color.NRGBA{R: 200, G: 160, B: 60, A: 40}

	nrgba := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	draw.Draw(nrgba, nrgba.Bounds(), &image.Uniform{C: gold}, image.Point{}, draw.Src)

	// Premultiplied, so the generic (non-NRGBA) path is exercised too.
	rgba := image.NewRGBA(image.Rect(0, 0, 3, 2))
	draw.Draw(rgba, rgba.Bounds(), &image.Uniform{C: gold}, image.Point{}, draw.Src)

	for name, img := range map[string]image.Image{"NRGBA": nrgba, "RGBA": rgba} {
		t.Run(name, func(t *testing.T) {
			got := dropAlpha(img)
			if got.Bounds() != img.Bounds() {
				t.Fatalf("bounds = %v, want %v", got.Bounds(), img.Bounds())
			}
			c, _ := color.RGBAModel.Convert(got.At(1, 1)).(color.RGBA)
			// The RGBA source lost precision when premultiplied; allow a
			// rounding error of a few levels.
			if c.A != 0xff || absDiff(c.R, 200) > 4 || absDiff(c.G, 160) > 4 ||
				absDiff(c.B, 60) > 4 {
				t.Errorf("pixel = %v, want about {200 160 60 255}", c)
			}
		})
	}
}

func TestDropAlphaOpaqueUnchanged(t *testing.T) {
	img := solid(4, 4, red)
	if got := dropAlpha(img); got != image.Image(img) {
		t.Error("dropAlpha() copied an already opaque image")
	}
}

func absDiff(a, b uint8) uint8 {
	if a > b {
		return a - b
	}
	return b - a
}
