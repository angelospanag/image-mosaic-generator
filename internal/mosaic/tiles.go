package mosaic

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"github.com/angelospanag/image-mosaic-generator/internal/imageio"
	"golang.org/x/image/draw"
)

// Tile is a source image resized to a square, with its average colour.
type Tile struct {
	Image *image.RGBA
	Color color.RGBA
}

// LoadTiles reads every image in dirs, resizes each to size×size and records
// its average colour. Images are decoded and resized in parallel, one worker
// per CPU.
//
// Hidden files and subfolders are ignored. A file that cannot be decoded is
// logged and skipped, as one bad file should not stop the run. A folder that
// cannot be read is an error. Tiles come back in a stable order: by folder as
// given, then by file name.
func LoadTiles(ctx context.Context, dirs []string, size int, logger *slog.Logger) ([]Tile, error) {
	var paths []string
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, fmt.Errorf("read tile folder: %w", err)
		}
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			paths = append(paths, filepath.Join(dir, e.Name()))
		}
	}

	// Each worker writes only its own slot, so results needs no lock.
	results := make([]*Tile, len(paths))
	sem := make(chan struct{}, runtime.GOMAXPROCS(0))
	var wg sync.WaitGroup

dispatch:
	for i, path := range paths {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break dispatch
		}
		wg.Go(func() {
			defer func() { <-sem }()
			t, err := loadTile(path, size)
			if err != nil {
				logger.Warn("skipping tile", "path", path, "err", err)
				return
			}
			results[i] = &t
		})
	}
	wg.Wait()

	if err := ctx.Err(); err != nil {
		return nil, err
	}

	tiles := make([]Tile, 0, len(results))
	for _, t := range results {
		if t != nil {
			tiles = append(tiles, *t)
		}
	}
	return tiles, nil
}

func loadTile(path string, size int) (Tile, error) {
	src, err := imageio.Open(path)
	if err != nil {
		return Tile{}, err
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(img, img.Bounds(), dropAlpha(src), src.Bounds(), draw.Src, nil)
	return Tile{Image: img, Color: averageColor(img)}, nil
}
