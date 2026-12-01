package processor

import (
	"image"
	"image/color"
	"math"

	"github.com/disintegration/imaging"
)

func applySepia(img image.Image) image.Image {
	result := imaging.Clone(img)

	bounds := result.Bounds()

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {

			c := result.NRGBAAt(x, y)

			r := float64(c.R)
			g := float64(c.G)
			b := float64(c.B)

			result.SetNRGBA(x, y, color.NRGBA{
				R: clamp(0.393*r + 0.769*g + 0.189*b),
				G: clamp(0.349*r + 0.686*g + 0.168*b),
				B: clamp(0.272*r + 0.534*g + 0.131*b),
				A: c.A,
			})
		}
	}

	return result
}

func clamp(value float64) uint8 {
	return uint8(math.Min(255, math.Max(0, value)))
}
