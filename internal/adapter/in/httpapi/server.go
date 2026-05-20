package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

type Server struct {
	logger              appout.Logger
	snapshots           appout.MetricSnapshotRepository
	logs                appout.LogEntryRepository
	streamHub           *MetricStreamHub
	server              *http.Server
	defaultHistoryLimit int
	maxHistoryLimit     int
	allowAllOrigins     bool
	allowedOrigins      map[string]struct{}
}

type healthResponse struct {
	Status     string    `json:"status"`
	ServerTime time.Time `json:"serverTime"`
}

type latestResponse struct {
	Data *entity.MetricSnapshot `json:"data"`
}

type historyResponse struct {
	Data  []entity.MetricSnapshot `json:"data"`
	Count int                     `json:"count"`
}

type overviewResponse struct {
	Latest    *entity.MetricSnapshot  `json:"latest"`
	History   []entity.MetricSnapshot `json:"history"`
	Processes []entity.ProcessMetric  `json:"processes,omitempty"`
	Logs      []entity.LogEntry       `json:"logs,omitempty"`
	Count     int                     `json:"count"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func NewServer(
	addr string,
	snapshots appout.MetricSnapshotRepository,
	logs appout.LogEntryRepository,
	streamHub *MetricStreamHub,
	logger appout.Logger,
	allowedOrigins string,
	defaultHistoryLimit int,
	maxHistoryLimit int,
) *Server {
	if defaultHistoryLimit <= 0 {
		defaultHistoryLimit = 20
	}
	if maxHistoryLimit <= 0 {
		maxHistoryLimit = defaultHistoryLimit
	}
	if defaultHistoryLimit > maxHistoryLimit {
		defaultHistoryLimit = maxHistoryLimit
	}

	s := &Server{
		logger:              logger,
		snapshots:           snapshots,
		logs:                logs,
		streamHub:           streamHub,
		defaultHistoryLimit: defaultHistoryLimit,
		maxHistoryLimit:     maxHistoryLimit,
		allowedOrigins:      make(map[string]struct{}),
	}

	for _, origin := range strings.Split(allowedOrigins, ",") {
		origin = strings.TrimSpace(origin)
		if origin == "" {
			continue
		}
		if origin == "*" {
			s.allowAllOrigins = true
			s.allowedOrigins = map[string]struct{}{}
			break
		}
		s.allowedOrigins[origin] = struct{}{}
	}

	if len(s.allowedOrigins) == 0 && !s.allowAllOrigins {
		s.allowAllOrigins = true
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.wrap([]string{http.MethodGet}, s.handleHealth))
	mux.HandleFunc("/api/v1/metrics", s.wrap([]string{http.MethodGet}, s.handleOverview))
	mux.HandleFunc("/api/v1/metrics/latest", s.wrap([]string{http.MethodGet}, s.handleLatest))
	mux.HandleFunc("/api/v1/metrics/history", s.wrap([]string{http.MethodGet}, s.handleHistory))
	mux.HandleFunc("/api/v1/metrics/ws", s.handleMetricStream)
	mux.HandleFunc("/swagger", s.wrap([]string{http.MethodGet}, s.handleSwaggerRedirect))
	mux.HandleFunc("/swagger/", s.wrap([]string{http.MethodGet}, s.handleSwaggerUI))
	mux.HandleFunc("/swagger/openapi.json", s.wrap([]string{http.MethodGet}, s.handleOpenAPI))

	s.server = &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		s.logger.Info("http api server started", "addr", s.server.Addr)
		err := s.server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		s.logger.Info("http api server stopping")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := s.server.Shutdown(shutdownCtx); err != nil {
			return err
		}

		return <-errCh
	case err := <-errCh:
		return err
	}
}

func (s *Server) wrap(methods []string, handler func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.applyCommonHeaders(w, r)

		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", strings.Join(append(methods, http.MethodOptions), ", "))
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if !containsMethod(methods, r.Method) {
			s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		handler(w, r)
	}
}

func (s *Server) applyCommonHeaders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	origin := r.Header.Get("Origin")
	if origin == "" {
		if s.allowAllOrigins {
			w.Header().Set("Access-Control-Allow-Origin", "*")
		}
		return
	}

	if s.allowAllOrigins {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		return
	}

	if _, ok := s.allowedOrigins[origin]; ok {
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Add("Vary", "Origin")
	}
}

func (s *Server) isOriginAllowed(origin string) bool {
	if origin == "" || s.allowAllOrigins {
		return true
	}

	_, ok := s.allowedOrigins[origin]
	return ok
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.writeJSON(w, http.StatusOK, healthResponse{
		Status:     "ok",
		ServerTime: time.Now().UTC(),
	})
}

func (s *Server) handleLatest(w http.ResponseWriter, r *http.Request) {
	snapshot, ok := s.snapshots.Latest()
	if !ok {
		s.writeError(w, http.StatusNotFound, "no metric snapshots available yet")
		return
	}

	s.writeJSON(w, http.StatusOK, latestResponse{Data: &snapshot})
}

func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	limit, err := s.parseLimit(r)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	snapshots := s.snapshots.History(limit)
	s.writeJSON(w, http.StatusOK, historyResponse{
		Data:  snapshots,
		Count: len(snapshots),
	})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	limit, err := s.parseLimit(r)
	if err != nil {
		s.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var latest *entity.MetricSnapshot
	processes := []entity.ProcessMetric{}
	if snapshot, ok := s.snapshots.Latest(); ok {
		latest = &snapshot
		processes = snapshot.Processes
	}

	history := s.snapshots.History(limit)
	logs := []entity.LogEntry{}
	if s.logs != nil {
		logs = s.logs.Recent(limit)
	}

	s.writeJSON(w, http.StatusOK, overviewResponse{
		Latest:    latest,
		History:   history,
		Processes: processes,
		Logs:      logs,
		Count:     len(history),
	})
}

func (s *Server) handleMetricStream(w http.ResponseWriter, r *http.Request) {
	s.applyCommonHeaders(w, r)

	if r.Method != http.MethodGet {
		s.writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	if s.streamHub == nil {
		s.writeError(w, http.StatusServiceUnavailable, "websocket stream is not available")
		return
	}

	if err := s.streamHub.HandleConnection(w, r, s.isOriginAllowed); err != nil {
		s.logger.Error("websocket upgrade failed", "error", err, "remote_addr", r.RemoteAddr)
	}
}

func (s *Server) parseLimit(r *http.Request) (int, error) {
	rawLimit := strings.TrimSpace(r.URL.Query().Get("limit"))
	if rawLimit == "" {
		return s.defaultHistoryLimit, nil
	}

	limit, err := strconv.Atoi(rawLimit)
	if err != nil || limit <= 0 {
		return 0, errors.New("limit must be a positive integer")
	}

	if limit > s.maxHistoryLimit {
		limit = s.maxHistoryLimit
	}

	return limit, nil
}

func (s *Server) writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(payload); err != nil {
		s.logger.Error("failed to encode http response", "error", err)
	}
}

func (s *Server) writeError(w http.ResponseWriter, status int, message string) {
	s.writeJSON(w, status, errorResponse{Error: message})
}

func containsMethod(methods []string, method string) bool {
	for _, candidate := range methods {
		if candidate == method {
			return true
		}
	}

	return false
}
