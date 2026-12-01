package application

import (
	"context"
	"encoding/json"
	"path/filepath"
	"time"

	"image-processing-service/internal/domain"
	"image-processing-service/internal/ports"

	"github.com/google/uuid"
)

type TransformService struct {
	images    ports.ImageRepository
	jobs      ports.JobRepository
	storage   ports.FileStorage
	processor ports.ImageProcessor
	queue     ports.JobQueue
}

func NewTransformService(
	images ports.ImageRepository,
	jobs ports.JobRepository,
	storage ports.FileStorage,
	processor ports.ImageProcessor,
	queue ports.JobQueue,
) *TransformService {
	return &TransformService{
		images:    images,
		jobs:      jobs,
		storage:   storage,
		processor: processor,
		queue:     queue,
	}
}

func (s *TransformService) Submit(
	ctx context.Context,
	userID, imageID string,
	input ports.TransformInput,
) (domain.Job, error) {

	if _, err := uuid.Parse(imageID); err != nil {
		return domain.Job{}, domain.ErrInvalidInput
	}

	// Verify image ownership
	_, err := s.images.GetByID(ctx, userID, imageID)
	if err != nil {
		return domain.Job{}, err
	}

	transformations, err := json.Marshal(input)
	if err != nil {
		return domain.Job{}, err
	}

	now := time.Now().UTC()

	job := domain.Job{
		ID:              uuid.NewString(),
		UserID:          userID,
		ImageID:         imageID,
		Transformations: transformations,
		Status:          domain.JobPending,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	// Store job in memory
	if err := s.jobs.Create(ctx, job); err != nil {
		return domain.Job{}, err
	}

	// Submit job to worker pool
	if err := s.queue.Enqueue(job.ID); err != nil {
		_ = s.jobs.UpdateStatus(
			ctx, job.ID, domain.JobFailed, nil,
		)
		return domain.Job{}, err
	}

	return job, nil
}

func (s *TransformService) Process(
	ctx context.Context,
	jobID string,
) error {

	job, err := s.jobs.GetByID(ctx, jobID)
	if err != nil {
		return err
	}

	if err := s.jobs.UpdateStatus(
		ctx, job.ID, domain.JobProcessing, nil,
	); err != nil {
		return err
	}

	resultID, err := s.processImage(ctx, job)

	if err != nil {
		_ = s.jobs.UpdateStatus(
			ctx, job.ID, domain.JobFailed, nil,
		)
		return err
	}

	return s.jobs.UpdateStatus(
		ctx,
		job.ID,
		domain.JobCompleted,
		&resultID,
	)
}

func (s *TransformService) processImage(
	ctx context.Context,
	job domain.Job,
) (string, error) {

	// Retrieve source image
	source, err := s.images.GetByID(
		ctx, job.UserID, job.ImageID,
	)
	if err != nil {
		return "", err
	}

	// Read original image bytes
	data, err := s.storage.Read(ctx, source.StoragePath)
	if err != nil {
		return "", err
	}

	// Retrieve transformation parameters
	var input ports.TransformInput

	if err := json.Unmarshal(
		job.Transformations, &input,
	); err != nil {
		return "", err
	}

	// Apply transformations
	result, err := s.processor.Transform(data, input)
	if err != nil {
		return "", err
	}

	id := uuid.NewString()

	filename := id + "." + result.Metadata.Format

	path := filepath.Join("processed", filename)

	// Preserve the original image reference
	originalID := source.ID

	if source.OriginalImageID != nil {
		originalID = *source.OriginalImageID
	}

	img := domain.Image{
		ID:              id,
		UserID:          job.UserID,
		OriginalImageID: &originalID,
		Filename:        filename,
		StoragePath:     path,
		Format:          result.Metadata.Format,
		Width:           result.Metadata.Width,
		Height:          result.Metadata.Height,
		Size:            int64(len(result.Data)),
		CreatedAt:       time.Now().UTC(),
	}

	// Save processed image file
	if err := s.storage.Save(
		ctx, path, result.Data,
	); err != nil {
		return "", err
	}

	// Save processed image metadata
	if err := s.images.Create(ctx, img); err != nil {
		_ = s.storage.Delete(ctx, path)
		return "", err
	}

	return img.ID, nil
}

func (s *TransformService) GetJob(
	ctx context.Context,
	userID, jobID string,
) (domain.Job, error) {

	job, err := s.jobs.GetByID(ctx, jobID)
	if err != nil {
		return domain.Job{}, err
	}

	if job.UserID != userID {
		return domain.Job{}, domain.ErrJobNotFound
	}

	return job, nil
}
