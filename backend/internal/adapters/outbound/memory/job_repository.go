package memory

import (
	"context"
	"sync"
	"time"

	"image-processing-service/internal/domain"
)

type JobRepository struct {
	mu   sync.RWMutex
	jobs map[string]domain.Job
}

func NewJobRepository() *JobRepository {
	return &JobRepository{
		jobs: make(map[string]domain.Job),
	}
}

func (r *JobRepository) Create(
	ctx context.Context,
	job domain.Job,
) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.jobs[job.ID] = job

	return nil
}

func (r *JobRepository) GetByID(
	ctx context.Context,
	jobID string,
) (domain.Job, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()

	job, exists := r.jobs[jobID]

	if !exists {
		return domain.Job{}, domain.ErrJobNotFound
	}

	return job, nil
}

func (r *JobRepository) UpdateStatus(
	ctx context.Context,
	jobID string,
	status domain.JobStatus,
	resultImageID *string,
) error {

	r.mu.Lock()
	defer r.mu.Unlock()

	job, exists := r.jobs[jobID]

	if !exists {
		return domain.ErrJobNotFound
	}

	job.Status = status
	job.ResultImageID = resultImageID
	job.UpdatedAt = time.Now().UTC()

	r.jobs[jobID] = job

	return nil
}