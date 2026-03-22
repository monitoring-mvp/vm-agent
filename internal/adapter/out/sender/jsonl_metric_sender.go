package sender

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type JSONLMetricSender struct {
	path string
}

func NewJSONLMetricSender(path string) *JSONLMetricSender {
	return &JSONLMetricSender{path: path}
}

func (s *JSONLMetricSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	_ = ctx

	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}

	f, err := os.OpenFile(s.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	b, err := json.Marshal(metric)
	if err != nil {
		return err
	}

	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}

	return nil
}
