package fulfillment

import (
	"context"
	"log/slog"
)

type AutoConfirmJob struct {
	service *Service
	log     *slog.Logger
}

func NewAutoConfirmJob(service *Service, log *slog.Logger) *AutoConfirmJob {
	return &AutoConfirmJob{service: service, log: log}
}

func (j *AutoConfirmJob) Name() string {
	return "auto_confirm_fulfillment"
}

func (j *AutoConfirmJob) Run(ctx context.Context) error {
	count, err := j.service.AutoConfirmExpired(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		j.log.Info("auto-confirmed fulfillment requests", "count", count)
	}
	return nil
}
