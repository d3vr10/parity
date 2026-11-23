package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/parity/parity/pkg/queuevalkey"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/gateway/internal/api"
	"github.com/parity/parity/services/gateway/internal/calls"
	gwchat "github.com/parity/parity/services/gateway/internal/chat"
	"github.com/parity/parity/services/gateway/internal/chatrealtime"
	gwid "github.com/parity/parity/services/gateway/internal/identity"
	gwm "github.com/parity/parity/services/gateway/internal/matching"
	gwmod "github.com/parity/parity/services/gateway/internal/moderation"
	gwpres "github.com/parity/parity/services/gateway/internal/presence"
	gwp "github.com/parity/parity/services/gateway/internal/profiles"
	"github.com/parity/parity/services/gateway/internal/queuerealtime"
	"github.com/parity/parity/services/gateway/internal/telemetrytoken"
	gws "github.com/parity/parity/services/gateway/internal/ws"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := service.LoadConfig()
	if err != nil {
		panic(err)
	}
	log := service.NewLogger(cfg.LogLevel)
	shutdown, err := service.InitTracing(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	if cfg.PrivateKeyPath == "" {
		panic("PARITY_SERVICE_PRIVATE_KEY is required for gateway")
	}
	callsClient, callsConn, err := calls.Dial(ctx, cfg.CallsGRPCAddr, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer callsConn.Close()

	identityClient, identityConn, err := gwid.Dial(ctx, cfg.IdentityGRPCAddr, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer identityConn.Close()

	matchingClient, matchingConn, err := gwm.Dial(ctx, cfg.Peers.Matching, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer matchingConn.Close()

	profilesClient, profilesConn, err := gwp.Dial(ctx, cfg.Peers.Profiles, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer profilesConn.Close()

	chatClient, chatConn, err := gwchat.Dial(ctx, cfg.Peers.Chat, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer chatConn.Close()

	modClient, modConn, err := gwmod.Dial(ctx, cfg.Peers.Moderation, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer modConn.Close()

	presenceClient, presenceConn, err := gwpres.Dial(ctx, cfg.Peers.Presence, cfg.PrivateKeyPath)
	if err != nil {
		panic(err)
	}
	defer presenceConn.Close()
	presenceTracker := gwpres.NewTracker(presenceClient, log, 15*time.Second)

	chatHub := chatrealtime.NewHub()
	queueHub := queuerealtime.NewHub()

	var queueValkey *queuevalkey.Client
	if vk, err := queuevalkey.LoadFromSettings(queuevalkey.ValkeySettings{
		Addr:     cfg.Valkey.Addr,
		Username: cfg.Valkey.Username,
		Password: cfg.Valkey.Password,
		Disabled: cfg.Valkey.Disabled,
	}); err != nil {
		log.Warn("queue valkey subscriber disabled", "err", err)
	} else {
		queueValkey = vk
		defer func() { _ = queueValkey.Close() }()
		go queuerealtime.RunSubscriber(ctx, queueValkey, queueHub, log)
	}

	mux := http.NewServeMux()
	health.Mount(mux, health.Combine(
		health.Named{Name: "identity", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.IdentityGRPCAddr)
		}},
		health.Named{Name: "matching", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.Peers.Matching)
		}},
		health.Named{Name: "profiles", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.Peers.Profiles)
		}},
		health.Named{Name: "calls", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.CallsGRPCAddr)
		}},
		health.Named{Name: "chat", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.Peers.Chat)
		}},
		health.Named{Name: "moderation", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.Peers.Moderation)
		}},
		health.Named{Name: "presence", Fn: func(ctx context.Context) error {
			return health.DialGRPCHealth(ctx, cfg.Peers.Presence)
		}},
	))
	mux.Handle("/ws", &gws.Handler{Calls: callsClient, Identity: identityClient, Presence: presenceTracker, Log: log})
	mux.Handle("/ws/chat", &chatrealtime.WSHandler{Identity: identityClient, Chat: chatClient, Hub: chatHub, Presence: presenceTracker, Log: log})
	mux.Handle("/ws/queue", &queuerealtime.WSHandler{Identity: identityClient, Hub: queueHub, Presence: presenceTracker, Log: log})
	var tel *telemetrytoken.Service
	if secret := os.Getenv("PARITY_TELEMETRY_JWT_SECRET"); secret != "" {
		tel = telemetrytoken.New(secret, 5*time.Minute)
	}
	mux.Handle("/v1/", &api.Handler{
		Identity:     identityClient,
		Matching:     matchingClient,
		Profiles:     profilesClient,
		Calls:        callsClient,
		Chat:         chatClient,
		Moderation:   modClient,
		ChatRealtime: chatHub,
		Telemetry:    tel,
		Log:          log,
	})

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}
	go func() {
		log.Info("gateway listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server", "err", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	_ = srv.Shutdown(context.Background())
}
