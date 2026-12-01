package ports

type UploadInput struct {
	Filename string
	Data     []byte
}

type ImageMetadata struct {
	Format string
	Width  int
	Height int
}

type ImageFile struct {
	Filename string
	Format   string
	Data     []byte
}

type ResizeOptions struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type CropOptions struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type TransformInput struct {
	Resize    *ResizeOptions `json:"resize,omitempty"`
	Crop      *CropOptions   `json:"crop,omitempty"`
	Rotate    float64        `json:"rotate,omitempty"`
	Flip      bool           `json:"flip,omitempty"`
	Mirror    bool           `json:"mirror,omitempty"`
	Watermark string         `json:"watermark,omitempty"`
	Compress  int            `json:"compress,omitempty"`
	Format    string         `json:"format,omitempty"`
	Filter    string         `json:"filter,omitempty"`
}

type TransformResult struct {
	Data     []byte
	Metadata ImageMetadata
}
