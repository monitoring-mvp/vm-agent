package errors

import "errors"

var (
	ErrInvalidAgentID   = errors.New("invalid agent id")
	ErrInvalidHostname  = errors.New("invalid hostname")
	ErrInvalidCapturedAt = errors.New("invalid captured at")
	ErrInvalidCPUPercent = errors.New("invalid cpu usage percent")
)
