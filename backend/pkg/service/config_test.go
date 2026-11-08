package service

import (
	"os"
	"path/filepath"
	"testing"
)

type testCfg struct {
	ServiceName string `yaml:"service" env:"PARITY_SERVICE_NAME" required:"true"`
	LogLevel    string `yaml:"log_level" env:"PARITY_LOG_LEVEL" envDefault:"info"`
	Nest        struct {
		GRPC string `yaml:"grpc" env:"PARITY_GRPC_ADDR" envDefault:":50051"`
	} `yaml:"listen"`
}

func TestLoadYAMLOnly(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
service: matching
log_level: debug
listen:
  grpc: ":5999"
`), 0o600); err != nil {
		t.Fatal(err)
	}
	e := MapEnv{"PARITY_CONFIG": path}
	cfg, err := Load[testCfg](e)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServiceName != "matching" || cfg.LogLevel != "debug" || cfg.Nest.GRPC != ":5999" {
		t.Fatalf("%+v", cfg)
	}
}

func TestEnvOverridesYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	_ = os.WriteFile(path, []byte(`service: matching
log_level: debug`), 0o600)
	e := MapEnv{
		"PARITY_CONFIG": path,
		"PARITY_LOG_LEVEL": "warn",
	}
	cfg, err := Load[testCfg](e)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "warn" {
		t.Fatalf("got %q", cfg.LogLevel)
	}
}

func TestUnsetEnvDoesNotWipeYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	_ = os.WriteFile(path, []byte(`service: matching
log_level: debug`), 0o600)
	e := MapEnv{"PARITY_CONFIG": path}
	cfg, err := Load[testCfg](e)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("got %q", cfg.LogLevel)
	}
}

func TestExplicitEmptyEnvWipesYAML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	_ = os.WriteFile(path, []byte(`service: matching
log_level: debug`), 0o600)
	e := MapEnv{
		"PARITY_CONFIG":    path,
		"PARITY_LOG_LEVEL": "",
	}
	cfg, err := Load[testCfg](e)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.LogLevel != "" {
		t.Fatalf("got %q", cfg.LogLevel)
	}
}

func TestMissingOptionalFileOK(t *testing.T) {
	e := MapEnv{"PARITY_SERVICE_NAME": "bff"}
	cfg, err := Load[testCfg](e)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ServiceName != "bff" || cfg.LogLevel != "info" {
		t.Fatalf("%+v", cfg)
	}
}

func TestExplicitMissingConfigPathErrors(t *testing.T) {
	e := MapEnv{"PARITY_CONFIG": "/no/such/file.yaml"}
	_, err := Load[testCfg](e)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestUnknownYAMLKeyErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	_ = os.WriteFile(path, []byte(`service: matching
typo_field: x`), 0o600)
	e := MapEnv{
		"PARITY_CONFIG": path,
	}
	_, err := Load[testCfg](e)
	if err == nil {
		t.Fatal("expected unknown field error")
	}
}

func TestServiceNameRequired(t *testing.T) {
	_, err := Load[Base](MapEnv{})
	if err == nil {
		t.Fatal("expected required error")
	}
}
