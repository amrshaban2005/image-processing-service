package processor

import (
	"os"
	"testing"

	"image-processing-service/internal/ports"
)

func TestTransform(t *testing.T) {
	data, err := os.ReadFile("testdata/photo.jpg")
	if err != nil {
		t.Fatal(err)
	}

	p := NewImageProcessor()

	result, err := p.Transform(
		data,
		ports.TransformInput{
			Resize: &ports.ResizeOptions{
				Width:  800,
				Height: 600,
			},
			Filter:    "sepia",
			Watermark: "Image Processing Service",
			Format:    "png",
		},
	)

	if err != nil {
		t.Fatal(err)
	}

	if result.Metadata.Width != 800 ||
		result.Metadata.Height != 600 ||
		result.Metadata.Format != "png" {
		t.Fatal("unexpected image metadata")
	}

	err = os.WriteFile(
		"testdata/result.png",
		result.Data,
		0600,
	)

	if err != nil {
		t.Fatal(err)
	}
}