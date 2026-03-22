package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/monitoring-mvp/vm-agent/internal/adapter/in/scheduler"
	adapterclock "github.com/monitoring-mvp/vm-agent/internal/adapter/out/clock"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/collector"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/config"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/host"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/logger"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/sender"
	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/application/usecase"
)

type Application struct {
	runner *scheduler.TickerRunner
}

func (a *Application) Run(ctx context.Context) error {
	return a.runner.Run(ctx)
}

func BuildApplication() (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	log := logger.NewStdLogger()
	clk := adapterclock.NewSystemClock()
	col := collector.NewGopsutilCollector("/")
	hostInfo := host.NewOSHostInfoProvider(cfg.AgentID, cfg.Environment, cfg.AgentVersion)

	var senders []appout.MetricSender
	if cfg.EnableStdout {
		senders = append(senders, sender.NewStdoutMetricSender())
	}
	if cfg.EnableJSONL {
		senders = append(senders, sender.NewJSONLMetricSender(cfg.JSONLPath))
	}
	if cfg.EnableHTTP {
		if cfg.BackendURL == "" {
			return nil, fmt.Errorf("BACKEND_URL is required when ENABLE_HTTP_SENDER=true")
		}
		senders = append(senders, sender.NewHTTPMetricSender(cfg.BackendURL, cfg.AgentToken))
	}
	if len(senders) == 0 {
		return nil, fmt.Errorf("at least one sender must be enabled")
	}

	uc := &usecase.CollectAndSendMetricsUseCase{
		Collector: col,
		Sender:    sender.NewCompositeSender(senders...),
		Clock:     clk,
		HostInfo:  hostInfo,
		Logger:    log,
	}

	runner := scheduler.NewTickerRunner(time.Duration(cfg.IntervalSeconds)*time.Second, uc, log)
	return &Application{runner: runner}, nil
}
