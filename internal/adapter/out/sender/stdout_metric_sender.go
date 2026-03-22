package sender

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type StdoutMetricSender struct{}

func NewStdoutMetricSender() *StdoutMetricSender {
	return &StdoutMetricSender{}
}

func (s *StdoutMetricSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	_ = ctx

	b, err := json.Marshal(metric)
	if err != nil {
		return err
	}

	fmt.Println(string(b))
	return nil
}
