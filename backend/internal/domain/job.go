package domain

import (
	"encoding/json"
	"errors"
	"time"
)

var ErrJobNotFound = errors.New("job not found")
var ErrQueueFull = errors.New("job queue is full")

type JobStatus string

const (
	JobPending    JobStatus = "pending"
	JobProcessing JobStatus = "processing"
	JobCompleted  JobStatus = "completed"
	JobFailed     JobStatus = "failed"
)

type Job struct {
	ID              string          `json:"id"`
	UserID          string          `json:"user_id"`
	ImageID         string          `json:"image_id"`
	ResultImageID   *string         `json:"result_image_id,omitempty"`
	Transformations json.RawMessage `json:"transformations"`
	Status          JobStatus       `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}