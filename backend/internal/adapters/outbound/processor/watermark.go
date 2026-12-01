package processor

import (
	"image"
	"image/color"

	"github.com/disintegration/imaging"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

func applyWatermark(
	img image.Image,
	text string,
) image.Image {

	result := imaging.Clone(img)

	drawer := &font.Drawer{
		Dst:  result,
		Src:  image.NewUniform(color.White),
		Face: basicfont.Face7x13,
		Dot: fixed.P(
			10,
			result.Bounds().Dy()-10,
		),
	}

	drawer.DrawString(text)

	return result
}