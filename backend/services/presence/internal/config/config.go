package config

import (
	"time"

	"github.com/parity/parity/pkg/service"
)

// Config holds presence-specific tuning (see service.PresenceConfig).
type Config struct {
	GracePeriod       time.Duration
	HeartbeatInterval time.Duration
	ValkeyAddr        string
	DatabaseURL       string
	GetStatusesPerMin int
}

func Load() Config {
	pcfg, err := service.Load[service.PresenceConfig](service.OSEnv{})
	if err != nil {
		panic(err)
	}
	flat := pcfg.FlatConfig()
	return Config{
		GracePeriod:       time.Duration(pcfg.GraceSeconds) * time.Second,
		HeartbeatInterval: time.Duration(pcfg.HeartbeatSeconds) * time.Second,
		ValkeyAddr:        flat.Valkey.Addr,
		DatabaseURL:       service.DatabaseURLOr(flat, "postgres://presence:presence@127.0.0.1:5432/presence_db?sslmode=disable"),
		GetStatusesPerMin: pcfg.GetStatusesPerMin,
	}
}
