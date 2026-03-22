package logger

import "log"

type StdLogger struct{}

func NewStdLogger() *StdLogger {
	return &StdLogger{}
}

func (l *StdLogger) Info(msg string, args ...any) {
	log.Printf("INFO: %s %v", msg, args)
}

func (l *StdLogger) Error(msg string, args ...any) {
	log.Printf("ERROR: %s %v", msg, args)
}

func (l *StdLogger) Warn(msg string, args ...any) {
	log.Printf("WARN: %s %v", msg, args)
}
