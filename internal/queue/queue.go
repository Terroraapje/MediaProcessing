package queue

import "context"

type Queue interface {
	Enqueue(ctx context.Context, jobID int64) error
	Dequeue(ctx context.Context) (int64, error)
}
