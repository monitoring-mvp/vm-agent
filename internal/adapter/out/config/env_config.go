package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AgentID               string
	Environment           string
	AgentVersion          string
	IntervalSeconds       int
	EnablePostgresStore   bool
	PostgresURL           string
	PostgresRetentionDays int
	BackendURL            string
	AgentToken            string
	EnableStdout          bool
	EnableJSONL           bool
	JSONLPath             string
	EnableHTTP            bool
	EnableAPIServer       bool
	APIAddr               string
	APIAllowedOrigins     string
	SnapshotHistoryLimit  int
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AgentID:               os.Getenv("AGENT_ID"),
		Environment:           getOrDefault("ENVIRONMENT", "development"),
		AgentVersion:          getOrDefault("AGENT_VERSION", "0.1.0"),
		IntervalSeconds:       getInt("INTERVAL_SECONDS", 5),
		EnablePostgresStore:   getBool("ENABLE_POSTGRES_STORE", false),
		PostgresURL:           getOrDefault("POSTGRES_URL", "postgres://vm_agent:vm_agent@127.0.0.1:5432/vm_agent?sslmode=disable"),
		PostgresRetentionDays: getInt("POSTGRES_RETENTION_DAYS", 14),
		BackendURL:            os.Getenv("BACKEND_URL"),
		AgentToken:            os.Getenv("AGENT_TOKEN"),
		EnableStdout:          getBool("ENABLE_STDOUT_SENDER", true),
		EnableJSONL:           getBool("ENABLE_JSONL_SENDER", true),
		JSONLPath:             getOrDefault("JSONL_PATH", "./tmp/metrics.jsonl"),
		EnableHTTP:            getBool("ENABLE_HTTP_SENDER", false),
		EnableAPIServer:       getBool("ENABLE_API_SERVER", true),
		APIAddr:               getOrDefault("API_ADDR", ":8080"),
		APIAllowedOrigins:     getOrDefault("API_ALLOWED_ORIGINS", "*"),
		SnapshotHistoryLimit:  getInt("SNAPSHOT_HISTORY_LIMIT", 120),
	}

	if cfg.AgentID == "" {
		return Config{}, fmt.Errorf("AGENT_ID is required")
	}
	if cfg.IntervalSeconds <= 0 {
		return Config{}, fmt.Errorf("INTERVAL_SECONDS must be greater than 0")
	}
	if cfg.EnablePostgresStore && cfg.PostgresURL == "" {
		return Config{}, fmt.Errorf("POSTGRES_URL is required when ENABLE_POSTGRES_STORE=true")
	}
	if cfg.EnablePostgresStore && cfg.PostgresRetentionDays <= 0 {
		return Config{}, fmt.Errorf("POSTGRES_RETENTION_DAYS must be greater than 0 when ENABLE_POSTGRES_STORE=true")
	}
	if cfg.EnableJSONL && cfg.JSONLPath == "" {
		return Config{}, fmt.Errorf("JSONL_PATH is required when ENABLE_JSONL_SENDER=true")
	}
	if cfg.EnableHTTP && cfg.BackendURL == "" {
		return Config{}, fmt.Errorf("BACKEND_URL is required when ENABLE_HTTP_SENDER=true")
	}
	if cfg.EnableAPIServer && cfg.APIAddr == "" {
		return Config{}, fmt.Errorf("API_ADDR is required when ENABLE_API_SERVER=true")
	}
	if cfg.SnapshotHistoryLimit <= 0 {
		return Config{}, fmt.Errorf("SNAPSHOT_HISTORY_LIMIT must be greater than 0")
	}

	return cfg, nil
}

func getOrDefault(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}

	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}

	return b
}

func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}

	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}

	return i
}
