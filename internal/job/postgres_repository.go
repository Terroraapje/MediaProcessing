package job

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, job *Job) error {
	query := `
		INSERT INTO jobs (status, input_url, output_url)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at, attempts, last_error
	`

	return r.pool.
		QueryRow(ctx, query, job.Status, job.InputURL, job.OutputURL).
		Scan(&job.ID, &job.CreatedAt, &job.UpdatedAt, &job.Attempts, &job.LastError)
}

func (r *PostgresRepository) FindByID(ctx context.Context, id int64) (*Job, error) {
	query := `
		SELECT id, status, input_url, output_url, attempts, last_error, created_at, updated_at 
		FROM jobs 
		WHERE id = $1
	`

	var j Job
	err := r.pool.
		QueryRow(ctx, query, id).
		Scan(&j.ID,
			&j.Status,
			&j.InputURL,
			&j.OutputURL,
			&j.Attempts,
			&j.LastError,
			&j.CreatedAt,
			&j.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &j, nil
}

func (r *PostgresRepository) UpdateProcessing(ctx context.Context, id int64) error {
	query := `
		UPDATE jobs
		SET status = $2, updated_at = now()
		WHERE id = $1
	`

	_, err := r.pool.Exec(ctx, query, id, StatusProcessing)
	return err
}

func (r *PostgresRepository) UpdateCompleted(ctx context.Context, id int64, outputURL string) error {
	query := `
		UPDATE jobs
		SET status = $2, output_url = $3, updated_at = now()
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, StatusCompleted, outputURL)
	return err
}

func (r *PostgresRepository) UpdateFailed(ctx context.Context, id int64, lastError string) error {
	query := `
		UPDATE jobs
		SET status = $2, last_error = $3, updated_at = now()
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, StatusFailed, lastError)
	return err
}

func (r *PostgresRepository) IncrementAttempts(ctx context.Context, id int64, lastError string) error {
	query := `
		UPDATE jobs
		SET attempts = attempts + 1,
		    last_error = $2,
		    updated_at = now()
		WHERE id = $1
	`
	_, err := r.pool.Exec(ctx, query, id, lastError)
	return err
}
