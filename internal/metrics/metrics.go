package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	JobsProcessed = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "jobs_processed_total",
			Help: "Total number of jobs processed.",
		},
	)
	JobsFailed = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "jobs_processed_failed",
			Help: "Total number of failed jobs.",
		},
	)
)

func Register() {
	prometheus.MustRegister(JobsProcessed, JobsFailed)
}
