package job

import "context"

type Repository interface {
	Create(ctx context.Context, job *Job) error
	FindByID(ctx context.Context, id int64) (*Job, error)

	UpdateProcessing(ctx context.Context, id int64) error
	UpdateCompleted(ctx context.Context, id int64, outputURL string) error
	UpdateFailed(ctx context.Context, id int64, lastError string) error
	IncrementAttempts(ctx context.Context, id int64, lastError string) error
}
