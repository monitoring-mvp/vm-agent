package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AgentID         string
	Environment     string
	AgentVersion    string
	IntervalSeconds int
	BackendURL      string
	AgentToken      string
	EnableStdout    bool
	EnableJSONL     bool
	JSONLPath       string
	EnableHTTP      bool
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AgentID:         os.Getenv("AGENT_ID"),
		Environment:     getOrDefault("ENVIRONMENT", "development"),
		AgentVersion:    getOrDefault("AGENT_VERSION", "0.1.0"),
		IntervalSeconds: getInt("INTERVAL_SECONDS", 5),
		BackendURL:      os.Getenv("BACKEND_URL"),
		AgentToken:      os.Getenv("AGENT_TOKEN"),
		EnableStdout:    getBool("ENABLE_STDOUT_SENDER", true),
		EnableJSONL:     getBool("ENABLE_JSONL_SENDER", true),
		JSONLPath:       getOrDefault("JSONL_PATH", "./tmp/metrics.jsonl"),
		EnableHTTP:      getBool("ENABLE_HTTP_SENDER", false),
	}

	if cfg.AgentID == "" {
		return Config{}, fmt.Errorf("AGENT_ID is required")
	}
	if cfg.IntervalSeconds <= 0 {
		return Config{}, fmt.Errorf("INTERVAL_SECONDS must be greater than 0")
	}
	if cfg.EnableJSONL && cfg.JSONLPath == "" {
		return Config{}, fmt.Errorf("JSONL_PATH is required when ENABLE_JSONL_SENDER=true")
	}
	if cfg.EnableHTTP && cfg.BackendURL == "" {
		return Config{}, fmt.Errorf("BACKEND_URL is required when ENABLE_HTTP_SENDER=true")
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
