// Command mosaic builds a photomosaic of a target image out of folders of
// smaller tile images.
//
// Usage:
//
//	mosaic --target-image photo.jpg --tile-folders tiles [--tile-folders more] [--tile-size 200] [--scale 10] [--output output]
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/angelospanag/image-mosaic-generator/internal/imageio"
	"github.com/angelospanag/image-mosaic-generator/internal/mosaic"
)

// stringList is a flag that can be given more than once.
type stringList []string

func (s *stringList) String() string { return strings.Join(*s, ",") }

func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))

	err := run(ctx, os.Args[1:], os.Stderr, logger)
	stop()

	switch {
	case err == nil:
	case errors.Is(err, flag.ErrHelp):
	default:
		fmt.Fprintln(os.Stderr, "mosaic:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, stderr io.Writer, logger *slog.Logger) error {
	fs := flag.NewFlagSet("mosaic", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var tileDirs stringList
	target := fs.String("target-image", "", "path to the target image (required)")
	fs.Var(&tileDirs, "tile-folders", "folder of tile images; repeat for more folders (required)")
	tileSize := fs.Int("tile-size", 200, "edge length of each square tile, in pixels")
	scale := fs.Int(
		"scale",
		10,
		"tiles per tile-size block of the target, per axis; the mosaic is about this many times the target's size",
	)
	outDir := fs.String("output", "output", "folder to write the mosaic to")

	if err := fs.Parse(args); err != nil {
		return err
	}
	switch {
	case *target == "":
		return errors.New("--target-image is required")
	case len(tileDirs) == 0:
		return errors.New("--tile-folders is required")
	case *tileSize <= 0:
		return errors.New("--tile-size must be positive")
	case *scale <= 0:
		return errors.New("--scale must be positive")
	}

	start := time.Now()
	opts := mosaic.Options{TileSize: *tileSize, Scale: *scale}

	src, err := imageio.Open(*target)
	if err != nil {
		return err
	}

	tiles, err := mosaic.LoadTiles(ctx, tileDirs, opts.TileSize, logger)
	if err != nil {
		return err
	}
	logger.Info("loaded tiles", "count", len(tiles))

	cols, rows := mosaic.Grid(src.Bounds(), opts)
	logger.Info("building mosaic",
		"grid", fmt.Sprintf("%dx%d", cols, rows),
		"pixels", fmt.Sprintf("%dx%d", cols*opts.TileSize, rows*opts.TileSize))

	img, err := mosaic.Build(ctx, src, tiles, opts)
	if err != nil {
		return err
	}

	path := imageio.OutputPath(*outDir, *target)
	if err := imageio.Save(path, img); err != nil {
		return err
	}
	logger.Info("wrote mosaic", "path", path, "took", time.Since(start).Round(time.Millisecond))
	return nil
}
