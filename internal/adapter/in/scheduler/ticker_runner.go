package scheduler

import (
	"context"
	"time"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
)

type Executable interface {
	Execute(ctx context.Context) error
}

type TickerRunner struct {
	interval time.Duration
	usecase  Executable
	logger   appout.Logger
}

func NewTickerRunner(interval time.Duration, usecase Executable, logger appout.Logger) *TickerRunner {
	return &TickerRunner{
		interval: interval,
		usecase:  usecase,
		logger:   logger,
	}
}

func (r *TickerRunner) Run(ctx context.Context) error {
	r.logger.Info("ticker runner started", "interval", r.interval)

	if err := r.usecase.Execute(ctx); err != nil {
		r.logger.Warn("initial execution failed", "error", err)
	}

	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.logger.Info("ticker runner stopped")
			return nil
		case <-ticker.C:
			if err := r.usecase.Execute(ctx); err != nil {
				r.logger.Error("scheduled execution failed", "error", err)
			}
		}
	}
}
