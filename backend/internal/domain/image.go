package domain

import (
	"errors"
	"time"
)

var ErrInvalidImage = errors.New("invalid image")
var ErrUnsupportedFormat = errors.New("unsupported image format")
var ErrImageNotFound = errors.New("image not found")
var ErrInvalidTransformation = errors.New("invalid transformation")

type Image struct {
	ID              string    `json:"id"`
	UserID          string    `json:"user_id"`
	OriginalImageID *string   `json:"original_image_id,omitempty"`
	Filename        string    `json:"filename"`
	StoragePath     string    `json:"-"`
	Format          string    `json:"format"`
	Width           int       `json:"width"`
	Height          int       `json:"height"`
	Size            int64     `json:"size"`
	CacheKey        *string   `json:"-"`
	CreatedAt       time.Time `json:"created_at"`
}