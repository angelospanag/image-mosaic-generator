package mosaic

import (
	"context"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"testing"
)

func tileOf(size int, c color.RGBA) Tile {
	return Tile{Image: solid(size, size, c), Color: c}
}

func TestGrid(t *testing.T) {
	tests := []struct {
		name       string
		w, h       int
		opts       Options
		cols, rows int
	}{
		{"exact fit", 400, 200, Options{TileSize: 100, Scale: 1}, 4, 2},
		{"remainder dropped", 450, 250, Options{TileSize: 100, Scale: 1}, 4, 2},
		{"scaled", 400, 200, Options{TileSize: 100, Scale: 10}, 40, 20},
		{"too narrow", 50, 200, Options{TileSize: 100, Scale: 10}, 0, 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cols, rows := Grid(image.Rect(0, 0, tt.w, tt.h), tt.opts)
			if cols != tt.cols || rows != tt.rows {
				t.Errorf("Grid() = %dx%d, want %dx%d", cols, rows, tt.cols, tt.rows)
			}
		})
	}
}

func TestBuild(t *testing.T) {
	const size = 10
	// Target: left half red, right half blue. 80x40 px with 10 px tiles and
	// scale 2 gives a 16x8 grid and an 160x80 mosaic.
	target := solid(80, 40, blue)
	draw.Draw(target, image.Rect(0, 0, 40, 40), &image.Uniform{C: red}, image.Point{}, draw.Src)

	tiles := []Tile{tileOf(size, green), tileOf(size, red), tileOf(size, blue)}
	opts := Options{TileSize: size, Scale: 2}

	out, err := Build(t.Context(), target, tiles, opts)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if got, want := out.Bounds(), image.Rect(0, 0, 160, 80); got != want {
		t.Fatalf("Build() bounds = %v, want %v", got, want)
	}

	// Check every cell away from the red/blue edge, where the resampling
	// filter blends the two colours.
	for row := range 8 {
		for col := range 16 {
			if col == 7 || col == 8 {
				continue
			}
			want := red
			if col > 8 {
				want = blue
			}
			if got := out.RGBAAt(col*size+size/2, row*size+size/2); got != want {
				t.Errorf("cell (%d,%d) = %v, want %v", col, row, got, want)
			}
		}
	}
}

func TestBuildErrors(t *testing.T) {
	tiles := []Tile{tileOf(10, red)}
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()

	tests := []struct {
		name   string
		ctx    context.Context
		target image.Image
		tiles  []Tile
		want   error
	}{
		{"no tiles", t.Context(), solid(100, 100, red), nil, ErrNoTiles},
		{"target too small", t.Context(), solid(5, 100, red), tiles, ErrTargetTooSmall},
		{"cancelled", cancelled, solid(100, 100, red), tiles, context.Canceled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Build(tt.ctx, tt.target, tt.tiles, Options{TileSize: 10, Scale: 1})
			if !errors.Is(err, tt.want) {
				t.Errorf("Build() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestBuildIgnoresTransparency(t *testing.T) {
	// A faint, mostly transparent gold target should match the gold tile,
	// not fade to black.
	target := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	draw.Draw(target, target.Bounds(),
		&image.Uniform{C: color.NRGBA{R: 200, G: 160, B: 60, A: 30}}, image.Point{}, draw.Src)

	gold := color.RGBA{R: 200, G: 160, B: 60, A: 255}
	tiles := []Tile{tileOf(10, black), tileOf(10, gold)}

	out, err := Build(t.Context(), target, tiles, Options{TileSize: 10, Scale: 1})
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if got := out.RGBAAt(5, 5); got != gold {
		t.Errorf("pixel = %v, want gold %v", got, gold)
	}
}
