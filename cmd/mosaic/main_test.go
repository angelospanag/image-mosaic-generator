package main

import (
	"bytes"
	"errors"
	"flag"
	"image"
	"image/color"
	"image/draw"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/angelospanag/image-mosaic-generator/internal/imageio"
)

func save(t *testing.T, path string, w, h int, c color.RGBA) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: c}, image.Point{}, draw.Src)
	if err := imageio.Save(path, img); err != nil {
		t.Fatal(err)
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.png")
	tilesA, tilesB := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	out := filepath.Join(dir, "out")

	save(t, target, 40, 20, color.RGBA{R: 250, A: 255})
	save(t, filepath.Join(tilesA, "red.png"), 10, 10, color.RGBA{R: 255, A: 255})
	save(t, filepath.Join(tilesB, "blue.png"), 10, 10, color.RGBA{B: 255, A: 255})

	var stderr bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&stderr, nil))
	args := []string{
		"--target-image", target,
		"--tile-folders", tilesA,
		"--tile-folders", tilesB,
		"--tile-size", "5",
		"--scale", "2",
		"--output", out,
	}
	if err := run(t.Context(), args, &stderr, logger); err != nil {
		t.Fatalf("run() error = %v\n%s", err, stderr.String())
	}

	img, err := imageio.Open(filepath.Join(out, "target_mosaic.png"))
	if err != nil {
		t.Fatal(err)
	}
	// 40x20 target, 5 px tiles, scale 2: a 16x8 grid of 5 px tiles.
	if got, want := img.Bounds(), image.Rect(0, 0, 80, 40); got != want {
		t.Errorf("mosaic bounds = %v, want %v", got, want)
	}
	if got, want := color.RGBAModel.Convert(
		img.At(2, 2),
	), (color.RGBA{R: 255, A: 255}); got != want {
		t.Errorf("mosaic pixel = %v, want %v (red tile)", got, want)
	}
	if !strings.Contains(stderr.String(), "count=2") {
		t.Errorf("log does not report 2 tiles loaded:\n%s", stderr.String())
	}
}

func TestRunFlagErrors(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{"no target", []string{"--tile-folders", "x"}, "--target-image is required"},
		{"no tiles", []string{"--target-image", "x.jpg"}, "--tile-folders is required"},
		{
			"zero tile size",
			[]string{"--target-image", "x.jpg", "--tile-folders", "x", "--tile-size", "0"},
			"--tile-size must be positive",
		},
		{
			"negative scale",
			[]string{"--target-image", "x.jpg", "--tile-folders", "x", "--scale", "-1"},
			"--scale must be positive",
		},
		{"unknown flag", []string{"--nope"}, "flag provided but not defined"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr bytes.Buffer
			err := run(t.Context(), tt.args, &stderr, slog.New(slog.DiscardHandler))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("run() error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestRunHelp(t *testing.T) {
	var stderr bytes.Buffer
	err := run(t.Context(), []string{"-h"}, &stderr, slog.New(slog.DiscardHandler))
	if !errors.Is(err, flag.ErrHelp) {
		t.Errorf("run(-h) error = %v, want %v", err, flag.ErrHelp)
	}
	if !strings.Contains(stderr.String(), "-tile-folders") {
		t.Errorf("usage does not list flags:\n%s", stderr.String())
	}
}
