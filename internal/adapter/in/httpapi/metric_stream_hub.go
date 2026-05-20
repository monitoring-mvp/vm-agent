package httpapi

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	appout "github.com/monitoring-mvp/vm-agent/internal/application/port/out"
	"github.com/monitoring-mvp/vm-agent/internal/domain/entity"
)

const (
	wsOpText  = 0x1
	wsOpClose = 0x8
	wsOpPing  = 0x9
	wsOpPong  = 0xA

	wsCloseNormalClosure   = 1000
	wsCloseProtocolError   = 1002
	wsClosePolicyViolation = 1008
	wsCloseMessageTooBig   = 1009

	wsPingInterval   = 30 * time.Second
	wsWriteTimeout   = 5 * time.Second
	wsMaxFrameSize   = 4 * 1024
	wsSendBufferSize = 8
)

type MetricStreamHub struct {
	snapshots    appout.MetricSnapshotRepository
	logs         appout.LogEntryRepository
	logger       appout.Logger
	historyLimit int

	mu      sync.RWMutex
	clients map[*metricStreamClient]struct{}
}

type metricStreamEvent struct {
	Event string `json:"event"`
	overviewResponse
	Health healthResponse `json:"health"`
}

type metricStreamClient struct {
	hub  *MetricStreamHub
	conn *websocketConn
	send chan []byte
	once sync.Once
}

type websocketConn struct {
	conn    net.Conn
	reader  *bufio.Reader
	writer  *bufio.Writer
	writeMu sync.Mutex
}

func NewMetricStreamHub(
	snapshots appout.MetricSnapshotRepository,
	logs appout.LogEntryRepository,
	logger appout.Logger,
	historyLimit int,
) *MetricStreamHub {
	if historyLimit <= 0 {
		historyLimit = 1
	}

	return &MetricStreamHub{
		snapshots:    snapshots,
		logs:         logs,
		logger:       logger,
		historyLimit: historyLimit,
		clients:      make(map[*metricStreamClient]struct{}),
	}
}

var _ appout.MetricStreamPublisher = (*MetricStreamHub)(nil)

func (h *MetricStreamHub) Publish(ctx context.Context, metric entity.MetricSnapshot) error {
	_ = ctx
	_ = metric

	payload, err := h.buildSnapshotPayload()
	if err != nil {
		return err
	}

	if len(payload) == 0 {
		return nil
	}

	h.broadcast(payload)
	return nil
}

func (h *MetricStreamHub) HandleConnection(
	w http.ResponseWriter,
	r *http.Request,
	originAllowed func(string) bool,
) error {
	conn, err := upgradeToWebSocket(w, r, originAllowed)
	if err != nil {
		if !errors.Is(err, errWebSocketHandshakeRejected) {
			return err
		}
		return nil
	}

	client := &metricStreamClient{
		hub:  h,
		conn: conn,
		send: make(chan []byte, wsSendBufferSize),
	}

	h.register(client)
	h.logger.Info("websocket client connected", "remote_addr", r.RemoteAddr, "clients", h.clientCount())

	if payload, err := h.buildSnapshotPayload(); err != nil {
		client.close()
		return err
	} else if len(payload) > 0 {
		client.enqueue(payload)
	}

	go h.writePump(client)
	go h.readPump(client)

	return nil
}

func (h *MetricStreamHub) register(client *metricStreamClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client] = struct{}{}
}

func (h *MetricStreamHub) unregister(client *metricStreamClient) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.clients, client)
}

func (h *MetricStreamHub) clientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()

	return len(h.clients)
}

func (h *MetricStreamHub) buildSnapshotPayload() ([]byte, error) {
	latest, ok := h.snapshots.Latest()
	if !ok {
		return nil, nil
	}

	history := h.snapshots.History(h.historyLimit)
	logs := []entity.LogEntry{}
	if h.logs != nil {
		logs = h.logs.Recent(h.historyLimit)
	}

	payload, err := json.Marshal(metricStreamEvent{
		Event: "snapshot",
		overviewResponse: overviewResponse{
			Latest:    &latest,
			History:   history,
			Processes: latest.Processes,
			Logs:      logs,
			Count:     len(history),
		},
		Health: healthResponse{
			Status:     "ok",
			ServerTime: time.Now().UTC(),
		},
	})
	if err != nil {
		return nil, fmt.Errorf("marshal websocket payload: %w", err)
	}

	return payload, nil
}

func (h *MetricStreamHub) broadcast(payload []byte) {
	h.mu.RLock()
	clients := make([]*metricStreamClient, 0, len(h.clients))
	for client := range h.clients {
		clients = append(clients, client)
	}
	h.mu.RUnlock()

	for _, client := range clients {
		client.enqueue(payload)
	}
}

func (h *MetricStreamHub) writePump(client *metricStreamClient) {
	ticker := time.NewTicker(wsPingInterval)
	defer ticker.Stop()
	defer client.close()

	for {
		select {
		case payload, ok := <-client.send:
			if !ok {
				return
			}

			if err := client.conn.writeText(payload); err != nil {
				h.logger.Error("websocket write failed", "error", err)
				return
			}
		case <-ticker.C:
			if err := client.conn.writePing(); err != nil {
				h.logger.Error("websocket ping failed", "error", err)
				return
			}
		}
	}
}

func (h *MetricStreamHub) readPump(client *metricStreamClient) {
	defer client.close()

	for {
		opcode, payload, err := client.conn.readFrame(wsMaxFrameSize)
		if err != nil {
			if !isWebSocketCloseError(err) && !errors.Is(err, net.ErrClosed) {
				h.logger.Error("websocket read failed", "error", err)
			}
			return
		}

		switch opcode {
		case wsOpPing:
			if err := client.conn.writePong(payload); err != nil {
				h.logger.Error("websocket pong failed", "error", err)
				return
			}
		case wsOpClose:
			_ = client.conn.writeClose(wsCloseNormalClosure, "")
			return
		case wsOpPong, wsOpText:
			continue
		default:
			_ = client.conn.writeClose(wsCloseProtocolError, "unsupported frame")
			return
		}
	}
}

func (c *metricStreamClient) enqueue(payload []byte) {
	select {
	case c.send <- payload:
	default:
		c.hub.logger.Info("websocket client is too slow, closing connection")
		c.close()
	}
}

func (c *metricStreamClient) close() {
	c.once.Do(func() {
		c.hub.unregister(c)
		close(c.send)
		_ = c.conn.close()
		c.hub.logger.Info("websocket client disconnected", "clients", c.hub.clientCount())
	})
}

var errWebSocketHandshakeRejected = errors.New("websocket handshake rejected")

func upgradeToWebSocket(
	w http.ResponseWriter,
	r *http.Request,
	originAllowed func(string) bool,
) (*websocketConn, error) {
	if !headerHasToken(r.Header, "Connection", "upgrade") || !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
		http.Error(w, "upgrade required", http.StatusUpgradeRequired)
		return nil, errWebSocketHandshakeRejected
	}

	if version := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Version")); version != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, "unsupported websocket version", http.StatusUpgradeRequired)
		return nil, errWebSocketHandshakeRejected
	}

	if origin := strings.TrimSpace(r.Header.Get("Origin")); origin != "" && !originAllowed(origin) {
		http.Error(w, "origin not allowed", http.StatusForbidden)
		return nil, errWebSocketHandshakeRejected
	}

	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		http.Error(w, "missing websocket key", http.StatusBadRequest)
		return nil, errWebSocketHandshakeRejected
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, errors.New("http server does not support hijacking")
	}

	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, fmt.Errorf("hijack websocket connection: %w", err)
	}

	acceptKey := computeWebSocketAccept(key)
	if _, err := rw.WriteString("HTTP/1.1 101 Switching Protocols\r\n"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if _, err := rw.WriteString("Upgrade: websocket\r\n"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if _, err := rw.WriteString("Connection: Upgrade\r\n"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if _, err := rw.WriteString("Sec-WebSocket-Accept: " + acceptKey + "\r\n\r\n"); err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := rw.Flush(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return &websocketConn{
		conn:   conn,
		reader: rw.Reader,
		writer: rw.Writer,
	}, nil
}

func computeWebSocketAccept(key string) string {
	hash := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	return base64.StdEncoding.EncodeToString(hash[:])
}

func headerHasToken(header http.Header, key string, token string) bool {
	for _, candidate := range header.Values(key) {
		for _, part := range strings.Split(candidate, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}

	return false
}

func (c *websocketConn) readFrame(maxPayloadSize int) (byte, []byte, error) {
	first, err := c.reader.ReadByte()
	if err != nil {
		return 0, nil, err
	}

	second, err := c.reader.ReadByte()
	if err != nil {
		return 0, nil, err
	}

	if first&0x80 == 0 {
		return 0, nil, errors.New("fragmented websocket frames are not supported")
	}

	opcode := first & 0x0F
	masked := second&0x80 != 0
	if !masked {
		return 0, nil, errors.New("client websocket frames must be masked")
	}

	payloadLen, err := c.readPayloadLength(second & 0x7F)
	if err != nil {
		return 0, nil, err
	}

	if payloadLen > int64(maxPayloadSize) {
		return 0, nil, errors.New("websocket frame exceeded maximum size")
	}

	var mask [4]byte
	if _, err := io.ReadFull(c.reader, mask[:]); err != nil {
		return 0, nil, err
	}

	payload := make([]byte, payloadLen)
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		return 0, nil, err
	}

	for index := range payload {
		payload[index] ^= mask[index%len(mask)]
	}

	return opcode, payload, nil
}

func (c *websocketConn) readPayloadLength(lengthByte byte) (int64, error) {
	switch lengthByte {
	case 126:
		var size uint16
		if err := binary.Read(c.reader, binary.BigEndian, &size); err != nil {
			return 0, err
		}
		return int64(size), nil
	case 127:
		var size uint64
		if err := binary.Read(c.reader, binary.BigEndian, &size); err != nil {
			return 0, err
		}
		if size > uint64(^uint(0)>>1) {
			return 0, errors.New("websocket frame is too large")
		}
		return int64(size), nil
	default:
		return int64(lengthByte), nil
	}
}

func (c *websocketConn) writeText(payload []byte) error {
	return c.writeFrame(wsOpText, payload)
}

func (c *websocketConn) writePing() error {
	return c.writeFrame(wsOpPing, nil)
}

func (c *websocketConn) writePong(payload []byte) error {
	return c.writeFrame(wsOpPong, payload)
}

func (c *websocketConn) writeClose(code uint16, reason string) error {
	payload := make([]byte, 2+len(reason))
	binary.BigEndian.PutUint16(payload[:2], code)
	copy(payload[2:], reason)
	return c.writeFrame(wsOpClose, payload)
}

func (c *websocketConn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()

	if err := c.conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout)); err != nil {
		return err
	}
	defer func() {
		_ = c.conn.SetWriteDeadline(time.Time{})
	}()

	header := []byte{0x80 | opcode}
	payloadLen := len(payload)

	switch {
	case payloadLen < 126:
		header = append(header, byte(payloadLen))
	case payloadLen <= 65535:
		header = append(header, 126, byte(payloadLen>>8), byte(payloadLen))
	default:
		header = append(header, 127)
		size := make([]byte, 8)
		binary.BigEndian.PutUint64(size, uint64(payloadLen))
		header = append(header, size...)
	}

	if _, err := c.writer.Write(header); err != nil {
		return err
	}

	if payloadLen > 0 {
		if _, err := c.writer.Write(payload); err != nil {
			return err
		}
	}

	return c.writer.Flush()
}

func (c *websocketConn) close() error {
	return c.conn.Close()
}

func isWebSocketCloseError(err error) bool {
	if errors.Is(err, io.EOF) {
		return true
	}

	message := err.Error()
	return strings.Contains(message, "closed network connection")
}
