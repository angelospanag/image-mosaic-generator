package mosaic

import (
	"context"
	"errors"
	"image/color"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/angelospanag/image-mosaic-generator/internal/imageio"
)

var discard = slog.New(slog.DiscardHandler)

func writeImage(t *testing.T, path string, c color.RGBA) {
	t.Helper()
	if err := imageio.Save(path, solid(30, 20, c)); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestLoadTiles(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	writeImage(t, filepath.Join(a, "2-blue.png"), blue)
	writeImage(t, filepath.Join(a, "1-red.png"), red)
	writeImage(t, filepath.Join(b, "green.bmp"), green)
	writeFile(t, filepath.Join(a, "notes.txt"), "not an image")
	writeFile(t, filepath.Join(a, ".DS_Store"), "hidden")
	if err := os.Mkdir(filepath.Join(a, "nested"), 0o750); err != nil {
		t.Fatal(err)
	}
	writeImage(t, filepath.Join(a, "nested", "white.png"), white)

	tiles, err := LoadTiles(t.Context(), []string{a, b}, 8, discard)
	if err != nil {
		t.Fatalf("LoadTiles() error = %v", err)
	}

	// Folder order, then name order; notes.txt skipped, hidden file and
	// subfolder ignored.
	want := []color.RGBA{red, blue, green}
	if len(tiles) != len(want) {
		t.Fatalf("LoadTiles() returned %d tiles, want %d", len(tiles), len(want))
	}
	for i, tile := range tiles {
		if tile.Color != want[i] {
			t.Errorf("tile %d colour = %v, want %v", i, tile.Color, want[i])
		}
		if got := tile.Image.Bounds().Size(); got.X != 8 || got.Y != 8 {
			t.Errorf("tile %d size = %v, want 8x8", i, got)
		}
	}
}

func TestLoadTilesMissingFolder(t *testing.T) {
	_, err := LoadTiles(t.Context(), []string{filepath.Join(t.TempDir(), "missing")}, 8, discard)
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadTiles() error = %v, want %v", err, fs.ErrNotExist)
	}
}

func TestLoadTilesCancelled(t *testing.T) {
	dir := t.TempDir()
	writeImage(t, filepath.Join(dir, "red.png"), red)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	if _, err := LoadTiles(ctx, []string{dir}, 8, discard); !errors.Is(err, context.Canceled) {
		t.Errorf("LoadTiles() error = %v, want %v", err, context.Canceled)
	}
}
