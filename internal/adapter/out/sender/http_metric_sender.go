package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type HTTPMetricSender struct {
	client     *http.Client
	backendURL string
	token      string
}

func NewHTTPMetricSender(backendURL, token string) *HTTPMetricSender {
	return &HTTPMetricSender{
		client:     &http.Client{Timeout: 10 * time.Second},
		backendURL: backendURL,
		token:      token,
	}
}

func (s *HTTPMetricSender) Send(ctx context.Context, metric entity.MetricSnapshot) error {
	body, err := json.Marshal(metric)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.backendURL, bytes.NewBuffer(body))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if s.token != "" {
		req.Header.Set("Authorization", "Bearer "+s.token)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}
