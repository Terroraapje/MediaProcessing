package job

import (
	"MediaProcessing/internal/metrics"
	"MediaProcessing/internal/queue"
	"context"
)

type Service struct {
	repo  Repository
	queue queue.Queue
}

type Queue interface {
	Enqueue(ctx context.Context, jobID int64) error
}

func NewService(repo Repository, queue queue.Queue) *Service {
	return &Service{repo: repo, queue: queue}
}

func (s *Service) CreateJob(ctx context.Context, inputUrl string) (*Job, error) {
	j := &Job{Status: "pending", InputURL: inputUrl}

	if err := s.repo.Create(ctx, j); err != nil {
		return nil, err
	}

	if err := s.queue.Enqueue(ctx, j.ID); err != nil {
		return nil, err
	}

	return j, nil
}

func (s *Service) GetJob(ctx context.Context, id int64) (*Job, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *Service) MarkProcessing(ctx context.Context, id int64) error {
	return s.repo.UpdateProcessing(ctx, id)
}

func (s *Service) MarkCompleted(ctx context.Context, id int64, outputURL string) error {
	metrics.JobsProcessed.Inc()
	return s.repo.UpdateCompleted(ctx, id, outputURL)
}

func (s *Service) MarkFailed(ctx context.Context, id int64, lastError string) error {
	metrics.JobsFailed.Inc()
	return s.repo.UpdateFailed(ctx, id, lastError)
}

func (s *Service) IncrementAttempts(ctx context.Context, id int64, lastError string) error {
	return s.repo.IncrementAttempts(ctx, id, lastError)
}
