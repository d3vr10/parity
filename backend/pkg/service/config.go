package service

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds common service settings loaded from the environment.
type Config struct {
	ServiceName string
	GRPCAddr    string
	HTTPAddr    string
	LogLevel    string
	OTelEndpoint string
	PrivateKeyPath string
	RegistryPath   string
	AllowlistPath  string
	CallsGRPCAddr  string
	IdentityGRPCAddr string
}

func LoadConfig() (Config, error) {
	name := os.Getenv("PARITY_SERVICE_NAME")
	if name == "" {
		return Config{}, fmt.Errorf("PARITY_SERVICE_NAME is required")
	}
	grpcAddr := envOr("PARITY_GRPC_ADDR", ":50051")
	httpAddr := envOr("PARITY_HTTP_ADDR", ":8080")
	return Config{
		ServiceName:    name,
		GRPCAddr:       grpcAddr,
		HTTPAddr:       httpAddr,
		LogLevel:       envOr("PARITY_LOG_LEVEL", "info"),
		OTelEndpoint:   os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		PrivateKeyPath: os.Getenv("PARITY_SERVICE_PRIVATE_KEY"),
		RegistryPath:   envOr("PARITY_SERVICE_REGISTRY", "deploy/compose/service-keys/registry.yaml"),
		AllowlistPath:  envOr("PARITY_GRPC_ALLOWLIST", "deploy/compose/service-keys/allowlist.yaml"),
		CallsGRPCAddr:  envOr("PARITY_CALLS_GRPC_ADDR", "127.0.0.1:50053"),
		IdentityGRPCAddr: envOr("PARITY_IDENTITY_GRPC_ADDR", "127.0.0.1:50052"),
	}, nil
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func DurationEnv(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return def
	}
	return d
}

func IntEnv(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
