package worker

import (
	"context"
	"log/slog"
	"sync"

	"image-processing-service/internal/ports"
)

type WorkerPool struct {
	jobs      <-chan string
	processor ports.JobProcessor
	count     int
	wg        sync.WaitGroup
}

func NewWorkerPool(
	jobs <-chan string,
	processor ports.JobProcessor,
	count int,
) *WorkerPool {

	return &WorkerPool{
		jobs:      jobs,
		processor: processor,
		count:     count,
	}
}

func (p *WorkerPool) Start() {
	for i := 0; i < p.count; i++ {
		p.wg.Add(1)

		go p.run(i + 1)
	}
}

func (p *WorkerPool) run(workerID int) {
	defer p.wg.Done()

	slog.Info("worker started", "worker_id", workerID)

	for jobID := range p.jobs {

		slog.Info("processing job",
			"worker_id", workerID,
			"job_id", jobID,
		)

		if err := p.processor.Process(
			context.Background(),
			jobID,
		); err != nil {

			slog.Error("job processing failed",
				"job_id", jobID,
				"error", err,
			)
		}
	}

	slog.Info("worker stopped", "worker_id", workerID)
}

func (p *WorkerPool) Wait() {
	p.wg.Wait()
}