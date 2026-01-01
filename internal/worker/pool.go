package worker

import (
	"MediaProcessing/internal/job"
	"MediaProcessing/internal/processing"
	"MediaProcessing/internal/queue"
	"context"
	"fmt"
	"sync"
	"time"
)

const maxAttempts = 5

type Pool struct {
	workerCount int
	queue       queue.Queue
	service     *job.Service
	processor   *processing.Processor

	wg sync.WaitGroup
}

func NewPool(workerCount int, queue queue.Queue, service *job.Service, processor *processing.Processor) *Pool {
	return &Pool{workerCount: workerCount, queue: queue, service: service, processor: processor}
}

func (p *Pool) Start(ctx context.Context) {
	for i := 1; i <= p.workerCount; i++ {
		workerID := i
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			p.runWorker(ctx, workerID)
		}()
	}
}

func (p *Pool) Wait() {
	p.wg.Wait()
}

func (p *Pool) runWorker(ctx context.Context, workerID int) {
	fmt.Println("worker started:", workerID)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("worker stopping:", workerID)
			return
		default:
		}

		jobID, err := p.queue.Dequeue(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			time.Sleep(200 * time.Millisecond)
			continue
		}

		workCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		_ = p.handleJob(workCtx, workerID, jobID)
		cancel()

	}
}

func (p *Pool) handleJob(ctx context.Context, workerID int, jobID int64) error {
	j, err := p.service.GetJob(ctx, jobID)
	if err != nil {
		return fmt.Errorf("load job: %w", err)
	}

	if j.Attempts >= maxAttempts {
		return fmt.Errorf("job %d has reached max attempts", jobID)
	}

	if err := p.service.MarkProcessing(ctx, jobID); err != nil {
		return fmt.Errorf("marking job %d as processing failed: %w", jobID, err)
	}

	fmt.Println("worker:", workerID, "processing job:", j.ID, "input:", j.InputURL)
	result, err := p.processor.Process(j.InputURL, jobID)

	//Success
	if err == nil {
		if err := p.service.MarkCompleted(ctx, jobID, result.OutputPath); err != nil {
			return fmt.Errorf("mark done: %w", err)
		}
		return nil
	}

	last := fmt.Sprintf("process failed: %v", err)

	// Persist failure attempt
	_ = p.service.IncrementAttempts(ctx, jobID, last)

	// Reload job to check attempts AFTER increment
	j, _ = p.service.GetJob(ctx, jobID)

	if j.Attempts >= maxAttempts {
		// Permanent failure
		_ = p.service.MarkFailed(ctx, jobID, last)
		return fmt.Errorf("job %d permanently failed", jobID)
	}

	// Retry: re-enqueue
	go func() {
		if err := p.queue.Enqueue(ctx, jobID); err != nil {
			fmt.Println("failed to re-enqueue job", jobID, ":", err)
		}
	}()

	return fmt.Errorf("job %d failed attempt %d, retrying", jobID, j.Attempts)
}
