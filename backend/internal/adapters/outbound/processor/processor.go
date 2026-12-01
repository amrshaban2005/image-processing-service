package processor

import (
	"bytes"
	"image"

	_ "image/jpeg"
	_ "image/png"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"
)

type ImageProcessor struct{}

func NewImageProcessor() *ImageProcessor {
	return &ImageProcessor{}
}

func (p *ImageProcessor) GetMetadata(
	data []byte,
) (ports.ImageMetadata, error) {

	config, format, err := image.DecodeConfig(
		bytes.NewReader(data),
	)

	if err != nil {
		return ports.ImageMetadata{}, domain.ErrInvalidImage
	}

	if format != "jpeg" && format != "png" {
		return ports.ImageMetadata{}, domain.ErrUnsupportedFormat
	}

	return ports.ImageMetadata{
		Format: format,
		Width:  config.Width,
		Height: config.Height,
	}, nil
}