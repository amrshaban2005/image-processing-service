package ports

import (
	"context"

	"image-processing-service/internal/domain"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByUsername(ctx context.Context, username string) (domain.User, error)
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, hash string) error
}

type TokenProvider interface {
	Generate(userID string) (string, error)
	Validate(token string) (string, error)
}

type ImageRepository interface {
	Create(ctx context.Context, image domain.Image) error
	List(
		ctx context.Context,
		userID string,
		limit, offset int,
	) ([]domain.Image, error)
	GetByID(
		ctx context.Context,
		userID, imageID string,
	) (domain.Image, error)
}

type FileStorage interface {
	Save(ctx context.Context, path string, data []byte) error
	Read(ctx context.Context, path string) ([]byte, error)
	Delete(ctx context.Context, path string) error
}

type ImageProcessor interface {
	GetMetadata(data []byte) (ImageMetadata, error)

	Transform(
		data []byte,
		input TransformInput,
	) (TransformResult, error)
}

type JobRepository interface {
	Create(ctx context.Context, job domain.Job) error

	GetByID(ctx context.Context, jobID string) (domain.Job, error)

	UpdateStatus(
		ctx context.Context,
		jobID string,
		status domain.JobStatus,
		resultImageID *string,
	) error
}

type JobQueue interface {
	Enqueue(jobID string) error
}
