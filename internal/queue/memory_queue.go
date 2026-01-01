package queue

import (
	"context"
	"fmt"
)

type MemoryQueue struct {
	jobs chan int64
}

func NewMemoryQueue(buffer int) *MemoryQueue {
	return &MemoryQueue{jobs: make(chan int64, buffer)}
}

func (q *MemoryQueue) Enqueue(ctx context.Context, jobID int64) error {
	select {
	case q.jobs <- jobID:
		fmt.Println("Enqueued job: ", jobID)
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (q *MemoryQueue) Jobs() <-chan int64 {
	return q.jobs
}
