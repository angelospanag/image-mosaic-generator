// Package mosaic builds photomosaics: it splits a target image into a grid and
// fills each cell with the tile whose average colour is closest to that cell's.
package mosaic

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"runtime"
	"sync"

	"golang.org/x/image/draw"
)

var (
	// ErrNoTiles is returned by Build when there are no tiles to place.
	ErrNoTiles = errors.New("no tile images")
	// ErrTargetTooSmall is returned by Build when the target is narrower or
	// shorter than one tile.
	ErrTargetTooSmall = errors.New("target image is smaller than one tile")
)

// Options control the mosaic's resolution.
type Options struct {
	// TileSize is the edge length of each square tile, in pixels.
	TileSize int
	// Scale is how many tiles cover each TileSize×TileSize block of the
	// target, per axis. The mosaic comes out roughly Scale times the target's
	// width and height.
	Scale int
}

// Grid returns how many tile columns and rows a target with the given bounds
// is split into.
func Grid(bounds image.Rectangle, opts Options) (cols, rows int) {
	return bounds.Dx() / opts.TileSize * opts.Scale, bounds.Dy() / opts.TileSize * opts.Scale
}

// Build renders the mosaic of target. Rows are filled in parallel, one worker
// per CPU. It stops early with ctx's error if ctx is cancelled.
func Build(
	ctx context.Context,
	target image.Image,
	tiles []Tile,
	opts Options,
) (*image.RGBA, error) {
	if len(tiles) == 0 {
		return nil, ErrNoTiles
	}
	cols, rows := Grid(target.Bounds(), opts)
	if cols == 0 || rows == 0 {
		return nil, fmt.Errorf("%w: target is %dx%d, tile size is %d",
			ErrTargetTooSmall, target.Bounds().Dx(), target.Bounds().Dy(), opts.TileSize)
	}

	// Downsample the target to one pixel per grid cell: that pixel is the
	// colour the cell's tile has to match.
	cells := image.NewRGBA(image.Rect(0, 0, cols, rows))
	draw.CatmullRom.Scale(cells, cells.Bounds(), dropAlpha(target), target.Bounds(), draw.Src, nil)

	palette := make([]color.RGBA, len(tiles))
	for i, t := range tiles {
		palette[i] = t.Color
	}

	size := opts.TileSize
	out := image.NewRGBA(image.Rect(0, 0, cols*size, rows*size))

	// Each grid row covers its own band of out's pixel rows, so workers never
	// write the same memory and need no lock.
	jobs := make(chan int)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for y := range jobs {
				for x := range cols {
					tile := tiles[nearest(palette, cells.RGBAAt(x, y))]
					r := image.Rect(x*size, y*size, (x+1)*size, (y+1)*size)
					draw.Draw(out, r, tile.Image, image.Point{}, draw.Src)
				}
			}
		})
	}

	var err error
feed:
	for y := range rows {
		select {
		case jobs <- y:
		case <-ctx.Done():
			err = ctx.Err()
			break feed
		}
	}
	close(jobs)
	wg.Wait()

	if err != nil {
		return nil, err
	}
	return out, nil
}
