package worker

import (
	"context"
	"sync/atomic"
	"testing"

	"image-processing-service/internal/adapters/outbound/queue"
)

type FakeProcessor struct {
	processed atomic.Int32
}

func (p *FakeProcessor) Process(
	ctx context.Context,
	jobID string,
) error {
	p.processed.Add(1)
	return nil
}

func TestWorkerPool(t *testing.T) {
	jobQueue := queue.NewChannelQueue(100)
	processor := &FakeProcessor{}

	pool := NewWorkerPool(
		jobQueue.Jobs(),
		processor,
		3,
	)

	pool.Start()

	for i := 0; i < 10; i++ {
		if err := jobQueue.Enqueue("test-job"); err != nil {
			t.Fatal(err)
		}
	}

	jobQueue.Close()
	pool.Wait()

	if processor.processed.Load() != 10 {
		t.Fatal("not all jobs were processed")
	}
}