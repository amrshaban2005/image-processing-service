package application

import (
	"context"
	"path/filepath"
	"time"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"

	"github.com/google/uuid"
)

type ImageService struct {
	images    ports.ImageRepository
	storage   ports.FileStorage
	processor ports.ImageProcessor
}

func NewImageService(
	images ports.ImageRepository,
	storage ports.FileStorage,
	processor ports.ImageProcessor,
) *ImageService {
	return &ImageService{
		images:    images,
		storage:   storage,
		processor: processor,
	}
}

func (s *ImageService) Upload(
	ctx context.Context,
	userID string,
	input ports.UploadInput,
) (domain.Image, error) {

	metadata, err := s.processor.GetMetadata(input.Data)
	if err != nil {
		return domain.Image{}, err
	}

	if metadata.Width > 5000 || metadata.Height > 5000 {
		return domain.Image{}, domain.ErrInvalidImage
	}

	id := uuid.NewString()

	path := filepath.Join(
		"originals",
		id+"."+metadata.Format,
	)

	img := domain.Image{
		ID:          id,
		UserID:      userID,
		Filename:    filepath.Base(input.Filename),
		StoragePath: path,
		Format:      metadata.Format,
		Width:       metadata.Width,
		Height:      metadata.Height,
		Size:        int64(len(input.Data)),
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.storage.Save(ctx, path, input.Data); err != nil {
		return domain.Image{}, err
	}

	if err := s.images.Create(ctx, img); err != nil {
		_ = s.storage.Delete(ctx, path)
		return domain.Image{}, err
	}

	return img, nil
}

func (s *ImageService) List(
	ctx context.Context,
	userID string,
	page, limit int,
) ([]domain.Image, error) {

	if page < 1 || page > 1000000 ||
		limit < 1 || limit > 100 {
		return nil, domain.ErrInvalidInput
	}

	offset := (page - 1) * limit

	return s.images.List(ctx, userID, limit, offset)
}

func (s *ImageService) Get(
	ctx context.Context,
	userID, imageID string,
) (domain.Image, error) {

	if _, err := uuid.Parse(imageID); err != nil {
		return domain.Image{}, domain.ErrInvalidInput
	}

	return s.images.GetByID(ctx, userID, imageID)
}

func (s *ImageService) GetFile(
	ctx context.Context,
	userID, imageID string,
) (ports.ImageFile, error) {

	img, err := s.Get(ctx, userID, imageID)
	if err != nil {
		return ports.ImageFile{}, err
	}

	data, err := s.storage.Read(ctx, img.StoragePath)
	if err != nil {
		return ports.ImageFile{}, err
	}

	return ports.ImageFile{
		Filename: img.Filename,
		Format:   img.Format,
		Data:     data,
	}, nil
}
