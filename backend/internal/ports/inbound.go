package ports

import (
	"context"
	"image-processing-service/internal/domain"
)

type AuthUseCase interface {
	Register(ctx context.Context, username, password string) (string, error)
	Login(ctx context.Context, username, password string) (string, error)
}

type ImageUseCase interface {
	Upload(
		ctx context.Context,
		userID string,
		input UploadInput,
	) (domain.Image, error)

	List(
		ctx context.Context,
		userID string,
		page, limit int,
	) ([]domain.Image, error)

	Get(
		ctx context.Context,
		userID, imageID string,
	) (domain.Image, error)

	GetFile(
		ctx context.Context,
		userID, imageID string,
	) (ImageFile, error)
}

type JobProcessor interface {
	Process(ctx context.Context, jobID string) error
}

type TransformUseCase interface {
	Submit(
		ctx context.Context,
		userID, imageID string,
		input TransformInput,
	) (domain.Job, error)

	GetJob(
		ctx context.Context,
		userID, jobID string,
	) (domain.Job, error)
}
