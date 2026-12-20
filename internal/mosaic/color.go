package mosaic

import (
	"image"
	"image/color"
	"math"
)

// averageColor returns the mean colour of img's pixels, rounded to the
// nearest 8-bit value per channel.
func averageColor(img *image.RGBA) color.RGBA {
	b := img.Bounds()
	var r, g, bl, n uint64
	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := img.Pix[img.PixOffset(b.Min.X, y):img.PixOffset(b.Max.X, y)]
		for i := 0; i < len(row); i += 4 {
			r += uint64(row[i])
			g += uint64(row[i+1])
			bl += uint64(row[i+2])
			n++
		}
	}
	if n == 0 {
		return color.RGBA{A: 0xff}
	}
	return color.RGBA{
		R: uint8((r + n/2) / n),
		G: uint8((g + n/2) / n),
		B: uint8((bl + n/2) / n),
		A: 0xff,
	}
}

// nearest returns the index of the palette colour closest to c, by squared
// Euclidean distance in RGB. Ties go to the lowest index. palette must not be
// empty.
func nearest(palette []color.RGBA, c color.RGBA) int {
	best, bestDist := 0, math.MaxInt
	for i, p := range palette {
		dr := int(p.R) - int(c.R)
		dg := int(p.G) - int(c.G)
		db := int(p.B) - int(c.B)
		d := dr*dr + dg*dg + db*db
		if d < bestDist {
			best, bestDist = i, d
			if d == 0 {
				break
			}
		}
	}
	return best
}
