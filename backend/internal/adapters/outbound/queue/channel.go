package queue

import "image-processing-service/internal/domain"

type ChannelQueue struct {
	jobs chan string
}

func NewChannelQueue(capacity int) *ChannelQueue {
	return &ChannelQueue{
		jobs: make(chan string, capacity),
	}
}

func (q *ChannelQueue) Enqueue(jobID string) error {
	select {
	case q.jobs <- jobID:
		return nil
	default:
		return domain.ErrQueueFull
	}
}

func (q *ChannelQueue) Jobs() <-chan string {
	return q.jobs
}

func (q *ChannelQueue) Close() {
	close(q.jobs)
}
