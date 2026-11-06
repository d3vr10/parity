package config

import (
	"os"
	"time"

	"github.com/parity/parity/pkg/service"
)

type Config struct {
	GracePeriod       time.Duration
	HeartbeatInterval time.Duration
	ValkeyAddr        string
	DatabaseURL       string
	GetStatusesPerMin int
}

func Load() Config {
	return Config{
		GracePeriod:       time.Duration(service.IntEnv("GRACE_SECONDS", 45)) * time.Second,
		HeartbeatInterval: time.Duration(service.IntEnv("HEARTBEAT_SECONDS", 15)) * time.Second,
		ValkeyAddr:        serviceEnv("VALKEY_ADDR", "127.0.0.1:6379"),
		DatabaseURL:       serviceEnv("PARITY_DATABASE_URL", "postgres://presence:presence@127.0.0.1:5432/presence_db?sslmode=disable"),
		GetStatusesPerMin: service.IntEnv("GET_STATUSES_RATE_LIMIT_PER_MIN", 60),
	}
}

func serviceEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
