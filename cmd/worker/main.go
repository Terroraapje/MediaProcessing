package worker

import (
	"MediaProcessing/internal/db"
	"MediaProcessing/internal/job"
	"MediaProcessing/internal/processing"
	"MediaProcessing/internal/queue"
	"MediaProcessing/internal/worker"
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	// --- Infra wiring ---
	dsn := "postgres://app:secret@localhost:5432/pipeline?sslmode=disable"

	pool, err := db.NewPostgresPool(dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	repo := job.NewPostgresRepository(pool)

	q := queue.NewRedisQueue("localhost:6379", "", 0, "jobs")
	service := job.NewService(repo, q)

	processor := processing.NewProcessor("./output")

	// --- Worker pool ---
	rootCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	wp := worker.NewPool(3, q, service, processor)

	fmt.Println("Worker process started")
	wp.Start(rootCtx)

	// --- Shutdown handling ---
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	<-sigCh

	fmt.Println("Worker shutting down...")
	cancel()

	wp.Wait()
	fmt.Println("Worker stopped")
}
