package scheduler

import (
	"context"
	"log/slog"
	"time"
)

type Job interface {
	Name() string
	Run(ctx context.Context) error
}

type Scheduler struct {
	interval time.Duration
	jobs     []Job
	log      *slog.Logger
}

func New(interval time.Duration, log *slog.Logger) *Scheduler {
	return &Scheduler{interval: interval, log: log}
}

func (s *Scheduler) Register(job Job) {
	s.jobs = append(s.jobs, job)
}

func (s *Scheduler) Start(ctx context.Context) {
	s.log.Info("scheduler started", "interval", s.interval.String())
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.log.Info("scheduler stopped")
			return
		case <-ticker.C:
			for _, job := range s.jobs {
				if err := job.Run(ctx); err != nil {
					s.log.Error("scheduler job failed", "job", job.Name(), "error", err)
				}
			}
		}
	}
}
