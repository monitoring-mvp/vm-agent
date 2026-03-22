package sender

import (
	"context"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type CompositeSender struct {
	senders []appout.MetricSender
}

func NewCompositeSender(senders ...appout.MetricSender) *CompositeSender {
	return &CompositeSender{senders: senders}
}

func (s *CompositeSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	for _, sender := range s.senders {
		if err := sender.Send(ctx, metric); err != nil {
			return err
		}
	}

	return nil
}
