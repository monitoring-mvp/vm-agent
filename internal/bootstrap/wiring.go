package bootstrap

import (
	"context"
	"fmt"
	"time"

	"github.com/monitoring-mvp/vm-agent/internal/adapter/in/httpapi"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/in/scheduler"
	adapterclock "github.com/monitoring-mvp/vm-agent/internal/adapter/out/clock"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/collector"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/config"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/host"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/logger"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/sender"
	"github.com/monitoring-mvp/vm-agent/internal/adapter/out/store"
	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/application/usecase"
)

type Application struct {
	runner    *scheduler.TickerRunner
	apiServer *httpapi.Server
	closeFn   func()
}

func (a *Application) Run(ctx context.Context) error {
	if a.closeFn != nil {
		defer a.closeFn()
	}

	if a.apiServer == nil {
		return a.runner.Run(ctx)
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	errCh := make(chan error, 2)

	go func() {
		errCh <- a.apiServer.Run(ctx)
	}()

	go func() {
		errCh <- a.runner.Run(ctx)
	}()

	var firstErr error
	for i := 0; i < 2; i++ {
		if err := <-errCh; err != nil && firstErr == nil {
			firstErr = err
			cancel()
		}
	}

	return firstErr
}

func BuildApplication() (*Application, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	var log appout.Logger = logger.NewStdLogger()
	clk := adapterclock.NewSystemClock()
	col := collector.NewGopsutilCollector("/")
	hostInfo := host.NewOSHostInfoProvider(cfg.AgentID, cfg.Environment, cfg.AgentVersion)
	baseLog := log

	var closeFn func()
	var snapshotRepository appout.MetricSnapshotRepository
	var logRepository appout.LogEntryRepository

	if cfg.EnablePostgresStore {
		persistence, err := store.NewPostgresPersistence(cfg.PostgresURL, cfg.PostgresRetentionDays, baseLog)
		if err != nil {
			return nil, err
		}

		snapshotRepository = persistence.Snapshots
		logRepository = persistence.Logs
		closeFn = persistence.Close
	} else {
		logRepository = store.NewInMemoryLogEntryRepository(maxInt(cfg.SnapshotHistoryLimit, 50))
	}

	log = logger.NewCapturingLogger(baseLog, logRepository, "vm-agent")

	var senders []appout.MetricSender
	var apiServer *httpapi.Server

	if cfg.EnableAPIServer && snapshotRepository == nil {
		snapshotRepository = store.NewInMemoryMetricSnapshotRepository(cfg.SnapshotHistoryLimit)
	}

	if snapshotRepository != nil {
		senders = append(senders, sender.NewMemoryMetricSender(snapshotRepository))
	}

	if cfg.EnableAPIServer {
		streamHub := httpapi.NewMetricStreamHub(
			snapshotRepository,
			logRepository,
			log,
			minInt(20, cfg.SnapshotHistoryLimit),
		)
		senders = append(senders, sender.NewRealtimeMetricSender(streamHub))
		apiServer = httpapi.NewServer(
			cfg.APIAddr,
			snapshotRepository,
			logRepository,
			streamHub,
			log,
			cfg.APIAllowedOrigins,
			minInt(20, cfg.SnapshotHistoryLimit),
			cfg.SnapshotHistoryLimit,
		)
	}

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
	return &Application{
		runner:    runner,
		apiServer: apiServer,
		closeFn:   closeFn,
	}, nil
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}

	return b
}
