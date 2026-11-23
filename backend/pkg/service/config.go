package service

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// Listen addresses for gRPC and HTTP.
type Listen struct {
	GRPC string `yaml:"grpc" env:"PARITY_GRPC_ADDR" envDefault:":50051"`
	HTTP string `yaml:"http" env:"PARITY_HTTP_ADDR" envDefault:":8080"`
}

// Auth paths for service keys and gRPC policy files.
type Auth struct {
	PrivateKey string `yaml:"private_key" env:"PARITY_SERVICE_PRIVATE_KEY"`
	Registry   string `yaml:"registry" env:"PARITY_SERVICE_REGISTRY" envDefault:"deploy/compose/service-keys/registry.yaml"`
	Allowlist  string `yaml:"allowlist" env:"PARITY_GRPC_ALLOWLIST" envDefault:"deploy/compose/service-keys/allowlist.yaml"`
}

// Database connection for services that own a Postgres DB.
type Database struct {
	URL string `yaml:"url" env:"PARITY_DATABASE_URL"`
}

// Peers are outbound gRPC dependencies (compose/k8s DNS hostnames in deploy).
type Peers struct {
	Identity   string `yaml:"identity" env:"PARITY_IDENTITY_GRPC_ADDR" envDefault:"127.0.0.1:50052"`
	Profiles   string `yaml:"profiles" env:"PARITY_PROFILES_GRPC_ADDR" envDefault:"127.0.0.1:50055"`
	Moderation string `yaml:"moderation" env:"PARITY_MODERATION_GRPC_ADDR" envDefault:"127.0.0.1:50054"`
	Matching   string `yaml:"matching" env:"PARITY_MATCHING_GRPC_ADDR" envDefault:"127.0.0.1:50051"`
	Calls      string `yaml:"calls" env:"PARITY_CALLS_GRPC_ADDR" envDefault:"127.0.0.1:50053"`
	Chat       string `yaml:"chat" env:"PARITY_CHAT_GRPC_ADDR" envDefault:"127.0.0.1:50056"`
	Presence   string `yaml:"presence" env:"PARITY_PRESENCE_GRPC_ADDR" envDefault:"127.0.0.1:50057"`
}

// Valkey settings for queue presence and gateway fan-out.
type Valkey struct {
	Addr     string `yaml:"addr" env:"VALKEY_ADDR" envDefault:"127.0.0.1:6379"`
	Username string `yaml:"username" env:"VALKEY_USERNAME" envDefault:"presence"`
	Password string `yaml:"password" env:"VALKEY_PRESENCE_PASSWORD"`
	Disabled bool   `yaml:"disabled" env:"PARITY_QUEUE_VALKEY_DISABLED" envTruthy:"1"`
}

// Base is the shared service configuration shape.
type Base struct {
	ServiceName  string `yaml:"service" env:"PARITY_SERVICE_NAME" required:"true"`
	LogLevel     string `yaml:"log_level" env:"PARITY_LOG_LEVEL" envDefault:"info"`
	OTelEndpoint string `yaml:"otel_endpoint" env:"OTEL_EXPORTER_OTLP_ENDPOINT"`
	Listen       Listen `yaml:"listen"`
	Auth         Auth   `yaml:"auth"`
	Database     Database `yaml:"database"`
	Peers        Peers  `yaml:"peers"`
	Valkey       Valkey `yaml:"valkey"`
}

func (b Base) FlatConfig() Config {
	return Config{
		ServiceName:      b.ServiceName,
		GRPCAddr:         b.Listen.GRPC,
		HTTPAddr:         b.Listen.HTTP,
		LogLevel:         b.LogLevel,
		OTelEndpoint:     b.OTelEndpoint,
		PrivateKeyPath:   b.Auth.PrivateKey,
		RegistryPath:     b.Auth.Registry,
		AllowlistPath:    b.Auth.Allowlist,
		CallsGRPCAddr:    b.Peers.Calls,
		IdentityGRPCAddr: b.Peers.Identity,
		DatabaseURL:      b.Database.URL,
		Peers:            b.Peers,
		Valkey:           b.Valkey,
	}
}

// Config holds flat service settings (legacy API used by existing mains).
type Config struct {
	ServiceName      string
	GRPCAddr         string
	HTTPAddr         string
	LogLevel         string
	OTelEndpoint     string
	PrivateKeyPath   string
	RegistryPath     string
	AllowlistPath    string
	CallsGRPCAddr    string
	IdentityGRPCAddr string
	DatabaseURL      string
	Peers            Peers
	Valkey           Valkey
}

func LoadConfig() (Config, error) {
	b, err := Load[Base](OSEnv{})
	if err != nil {
		return Config{}, err
	}
	return b.FlatConfig(), nil
}

// IdentityConfig extends Base with identity-specific settings.
type IdentityConfig struct {
	Base             `yaml:",inline"`
	UserJWTPrivateKey string `yaml:"user_jwt_private_key" env:"PARITY_USER_JWT_PRIVATE_KEY"`
	CORSOrigins      string `yaml:"cors_origins" env:"PARITY_CORS_ORIGINS"`
	WebAuthnRPID     string `yaml:"webauthn_rp_id" env:"PARITY_WEBAUTHN_RP_ID" envDefault:"localhost"`
	WebAuthnOrigin   string `yaml:"webauthn_origin" env:"PARITY_WEBAUTHN_ORIGIN" envDefault:"http://localhost:5173"`
	AppOrigin        string `yaml:"app_origin" env:"PARITY_APP_ORIGIN" envDefault:"http://localhost:5173"`
	GoogleClientID     string `yaml:"google_client_id" env:"PARITY_GOOGLE_CLIENT_ID"`
	GoogleClientSecret string `yaml:"google_client_secret" env:"PARITY_GOOGLE_CLIENT_SECRET"`
	SMTPHost string `yaml:"smtp_host" env:"PARITY_SMTP_HOST"`
	SMTPPort string `yaml:"smtp_port" env:"PARITY_SMTP_PORT" envDefault:"587"`
	SMTPUser string `yaml:"smtp_user" env:"PARITY_SMTP_USER"`
	SMTPPass string `yaml:"smtp_pass" env:"PARITY_SMTP_PASS"`
	SMTPFrom string `yaml:"smtp_from" env:"PARITY_SMTP_FROM"`
}

func (c IdentityConfig) FlatConfig() Config { return c.Base.FlatConfig() }

// PresenceConfig extends Base with presence tuning knobs.
type PresenceConfig struct {
	Base                  `yaml:",inline"`
	GraceSeconds          int `yaml:"grace_seconds" env:"GRACE_SECONDS" envDefault:"45"`
	HeartbeatSeconds      int `yaml:"heartbeat_seconds" env:"HEARTBEAT_SECONDS" envDefault:"15"`
	GetStatusesPerMin     int `yaml:"get_statuses_rate_limit_per_min" env:"GET_STATUSES_RATE_LIMIT_PER_MIN" envDefault:"60"`
}

func (c PresenceConfig) FlatConfig() Config { return c.Base.FlatConfig() }

// ProfilesConfig adds object-store settings used only by the profiles service.
type ProfilesConfig struct {
	Base `yaml:",inline"`
	S3Endpoint  string `yaml:"s3_endpoint" env:"PARITY_PROFILES_S3_ENDPOINT" envDefault:"127.0.0.1:9000"`
	S3Bucket    string `yaml:"s3_bucket" env:"PARITY_PROFILES_S3_BUCKET" envDefault:"parity-avatars"`
	S3AccessKey string `yaml:"s3_access_key" env:"PARITY_PROFILES_S3_ACCESS_KEY"`
	S3SecretKey string `yaml:"s3_secret_key" env:"PARITY_PROFILES_S3_SECRET_KEY"`
	S3UseSSL    bool   `yaml:"s3_use_ssl" env:"PARITY_PROFILES_S3_USE_SSL" envTruthy:"1"`
	S3Region    string `yaml:"s3_region" env:"PARITY_PROFILES_S3_REGION" envDefault:"us-east-1"`
	AvatarDayLimit  int `yaml:"avatar_day_limit" env:"PARITY_AVATAR_DAY_LIMIT" envDefault:"3"`
	AvatarWeekLimit int `yaml:"avatar_week_limit" env:"PARITY_AVATAR_WEEK_LIMIT" envDefault:"10"`
}

func (c ProfilesConfig) FlatConfig() Config { return c.Base.FlatConfig() }

// ParityctlConfig is the operator CLI: gRPC peers by default, SQL URLs for break-glass.
type ParityctlConfig struct {
	Auth  Auth  `yaml:"auth"`
	Peers Peers `yaml:"peers"`
	Database struct {
		Matching string `yaml:"matching" env:"PARITY_MATCHING_DATABASE_URL"`
		Identity string `yaml:"identity" env:"PARITY_IDENTITY_DATABASE_URL"`
		Chat     string `yaml:"chat" env:"PARITY_CHAT_DATABASE_URL"`
	} `yaml:"database"`
}

const defaultParityctlKey = "deploy/compose/service-keys/parityctl.key.pem"

func (c ParityctlConfig) PrivateKeyPath() string {
	if c.Auth.PrivateKey != "" {
		return c.Auth.PrivateKey
	}
	return defaultParityctlKey
}

func (c ParityctlConfig) RegistryPath() string {
	if c.Auth.Registry != "" {
		return c.Auth.Registry
	}
	return "deploy/compose/service-keys/registry.yaml"
}

func (c ParityctlConfig) MatchingURL(e Env) string {
	if c.Database.Matching != "" {
		return c.Database.Matching
	}
	if v, ok := e.Lookup("PARITY_DATABASE_URL"); ok && strings.Contains(v, "matching") {
		return v
	}
	return "postgres://matching:matching@127.0.0.1:5432/matching_db?sslmode=disable"
}

func (c ParityctlConfig) IdentityURL() string {
	if c.Database.Identity != "" {
		return c.Database.Identity
	}
	return "postgres://identity:identity@127.0.0.1:5432/identity_db?sslmode=disable"
}

func (c ParityctlConfig) ChatURL(e Env) string {
	if c.Database.Chat != "" {
		return c.Database.Chat
	}
	if v, ok := e.Lookup("PARITY_DATABASE_URL"); ok && strings.Contains(v, "chat") {
		return v
	}
	return "postgres://chat:chat@127.0.0.1:5432/chat_db?sslmode=disable"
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

// DatabaseURLOr returns db URL from config or a service-local compose default.
func DatabaseURLOr(cfg Config, fallback string) string {
	if cfg.DatabaseURL != "" {
		return cfg.DatabaseURL
	}
	return fallback
}

// EffectiveJWTPrivateKey prefers the user JWT key path, then the service key.
func EffectiveJWTPrivateKey(identity IdentityConfig) string {
	if identity.UserJWTPrivateKey != "" {
		return identity.UserJWTPrivateKey
	}
	return identity.Auth.PrivateKey
}
