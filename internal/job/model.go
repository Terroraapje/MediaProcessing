package job

import "time"

type Job struct {
	ID        int64
	Status    string
	InputURL  string
	OutputURL *string

	Attempts  int
	LastError *string

	CreatedAt time.Time
	UpdatedAt time.Time
}
