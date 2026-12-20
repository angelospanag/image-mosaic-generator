# Image Mosaic Generator

Create mosaics of images using a collection of smaller images.

## Features

- Converts a target image into a mosaic using folders of other images as source
- Matches each cell of the target to the tile with the closest average colour
- Supports multiple tile image folders
- Configurable tile size and scale for high-resolution results
- Loads tiles and builds the mosaic in parallel, using every CPU core
- Reads JPEG, PNG, GIF, BMP, TIFF and WebP; writes JPEG, PNG, BMP and TIFF
- Single static binary, no runtime dependencies

## Getting Started

[mise](https://mise.jdx.dev/) manages the pinned toolchain (Go 1.27, golangci-lint).

```bash
# macOS / Linux
curl https://mise.run | sh

# Windows
winget install jdx.mise
```

Activate mise in your shell (`~/.zshrc`):

```zsh
eval "$(mise activate zsh)"
```

Then, in the repo:

```bash
mise trust         # one-time
mise install       # downloads Go and golangci-lint
mise run build     # builds bin/mosaic
```

Or install the binary straight into `$GOBIN`:

```bash
go install github.com/angelospanag/image-mosaic-generator/cmd/mosaic@latest
```

## Usage

```bash
mosaic --target-image path/to/image.jpg --tile-folders path/to/tiles
```

Multiple tile folders:

```bash
mosaic --target-image photo.jpg \
  --tile-folders folder1 --tile-folders folder2 \
  --tile-size 100
```

Without installing, use `go run ./cmd/mosaic` in place of `mosaic`.

| Flag             | Default  | Description                                                                 |
|------------------|----------|-----------------------------------------------------------------------------|
| `--target-image` | required | Image to turn into a mosaic                                                 |
| `--tile-folders` | required | Folder of tile images; repeat the flag for more folders                     |
| `--tile-size`    | `200`    | Edge length of each square tile, in pixels                                  |
| `--scale`        | `10`     | Tiles per tile-size block of the target, per axis                           |
| `--output`       | `output` | Folder to write the mosaic to; created if missing                           |

The mosaic is saved as `<output>/<name>_mosaic<ext>`, in the target's format. GIF and WebP
targets are saved as PNG.

The mosaic comes out about `--scale` times the target's width and height, so it gets large
quickly: a 4000×3000 photo at the default scale makes a 40000×30000 image, which needs
about 4.8 GB of memory. Lower `--scale` for quicker, smaller results. JPEG cannot store
images wider or taller than 65535 pixels.

Hidden files and subfolders inside tile folders are ignored, and files that are not
readable images are skipped with a warning.

## Development

| Command              | Description                                           |
|----------------------|-------------------------------------------------------|
| `mise run build`     | Build the `mosaic` binary into `bin/`                 |
| `mise run test`      | Run tests with the race detector                      |
| `mise run test:cover`| Run tests and open an HTML coverage report            |
| `mise run fmt`       | Format code via `golangci-lint fmt`                   |
| `mise run lint`      | Lint code via `golangci-lint run`                     |
| `mise run vuln`      | Scan dependencies for known vulnerabilities           |
| `mise run deps`      | Update dependencies                                   |
| `mise run check`     | Format, lint, test and audit; run before pushing      |
| `mise run clean`     | Remove build, test and coverage artifacts             |
