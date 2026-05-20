package logger

import (
	"fmt"
	"strings"
	"time"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type CapturingLogger struct {
	base   appout.Logger
	repo   appout.LogEntryRepository
	source string
}

func NewCapturingLogger(base appout.Logger, repo appout.LogEntryRepository, source string) *CapturingLogger {
	return &CapturingLogger{
		base:   base,
		repo:   repo,
		source: source,
	}
}

func (l *CapturingLogger) Info(msg string, args ...any) {
	l.base.Info(msg, args...)
	l.capture("info", msg, args...)
}

func (l *CapturingLogger) Error(msg string, args ...any) {
	l.base.Error(msg, args...)
	l.capture("error", msg, args...)
}

func (l *CapturingLogger) Warn(msg string, args ...any) {
	l.base.Warn(msg, args...)
	l.capture("warning", msg, args...)
}

func (l *CapturingLogger) capture(level string, msg string, args ...any) {
	if l.repo == nil {
		return
	}

	message := strings.TrimSpace(msg)
	if len(args) > 0 {
		message = fmt.Sprintf("%s %v", message, args)
	}

	_ = l.repo.Append(entity.LogEntry{
		Timestamp: time.Now().UTC(),
		Level:     level,
		Source:    l.source,
		Message:   message,
	})
}
