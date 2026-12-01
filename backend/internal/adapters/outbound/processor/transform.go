package processor

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"

	"github.com/disintegration/imaging"
)

func (p *ImageProcessor) Transform(
	data []byte,
	input ports.TransformInput,
) (ports.TransformResult, error) {

	result := ports.TransformResult{}

	metadata, err := p.GetMetadata(data)
	if err != nil {
		return result, err
	}

	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return result, domain.ErrInvalidImage
	}

	// 1. Crop
	if input.Crop != nil {
		c := input.Crop
		bounds := img.Bounds()

		if c.X < 0 || c.Y < 0 ||
			c.Width <= 0 || c.Height <= 0 ||
			c.Width > bounds.Dx() ||
			c.Height > bounds.Dy() ||
			c.X > bounds.Dx()-c.Width ||
			c.Y > bounds.Dy()-c.Height {

			return result, domain.ErrInvalidTransformation
		}

		img = imaging.Crop(img, image.Rect(
			c.X, c.Y,
			c.X+c.Width,
			c.Y+c.Height,
		))
	}

	// 2. Resize
	if input.Resize != nil {
		r := input.Resize

		if r.Width <= 0 || r.Height <= 0 ||
			r.Width > 5000 || r.Height > 5000 {
			return result, domain.ErrInvalidTransformation
		}

		img = imaging.Resize(
			img,
			r.Width,
			r.Height,
			imaging.Lanczos,
		)
	}

	// 3. Rotate
	if input.Rotate != 0 {
		img = imaging.Rotate(
			img,
			math.Mod(input.Rotate, 360),
			color.Transparent,
		)
	}

	if img.Bounds().Dx() > 5000 ||
		img.Bounds().Dy() > 5000 {
		return result, domain.ErrInvalidTransformation
	}

	// 4. Flip vertically
	if input.Flip {
		img = imaging.FlipV(img)
	}

	// 5. Mirror horizontally
	if input.Mirror {
		img = imaging.FlipH(img)
	}

	// 6. Apply filter
	switch input.Filter {
	case "":
	case "grayscale":
		img = imaging.Grayscale(img)
	case "sepia":
		img = applySepia(img)
	default:
		return result, domain.ErrInvalidTransformation
	}

	// 7. Apply watermark
	if input.Watermark != "" {
		img = applyWatermark(img, input.Watermark)
	}

	// 8. Determine output format
	format := input.Format

	if format == "" {
		format = metadata.Format
	}

	// 9. Encode and compress
	var buffer bytes.Buffer

	quality := input.Compress

	if quality == 0 {
		quality = 90
	}

	if quality < 1 || quality > 100 {
		return result, domain.ErrInvalidTransformation
	}

	switch format {
	case "jpeg":
		err = imaging.Encode(
			&buffer,
			img,
			imaging.JPEG,
			imaging.JPEGQuality(quality),
		)

	case "png":
		err = imaging.Encode(
			&buffer,
			img,
			imaging.PNG,
			imaging.PNGCompressionLevel(png.BestCompression),
		)

	default:
		return result, domain.ErrUnsupportedFormat
	}

	if err != nil {
		return result, err
	}

	return ports.TransformResult{
		Data: buffer.Bytes(),
		Metadata: ports.ImageMetadata{
			Format: format,
			Width:  img.Bounds().Dx(),
			Height: img.Bounds().Dy(),
		},
	}, nil
}
