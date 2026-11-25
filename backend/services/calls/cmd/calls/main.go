package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	callsv1 "github.com/parity/parity/gen/go/parity/calls/v1"
	presencev1 "github.com/parity/parity/gen/go/parity/presence/v1"
	"github.com/parity/parity/pkg/callsvalkey"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/calls/internal/chatclient"
	callpresence "github.com/parity/parity/services/calls/internal/presence"
	"github.com/parity/parity/services/calls/internal/lifecycle"
	"github.com/parity/parity/services/calls/internal/moderationclient"
	"github.com/parity/parity/services/calls/internal/signaling"
	"github.com/parity/parity/services/calls/internal/outbox"
	srv "github.com/parity/parity/services/calls/internal/server"
	"github.com/parity/parity/services/calls/internal/store"
	"google.golang.org/grpc"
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

	dbURL := service.DatabaseURLOr(cfg, "postgres://calls:calls@127.0.0.1:5432/calls_db?sslmode=disable")
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	hub := signaling.NewHub()
	likes, err := callsvalkey.LoadFromEnv()
	if err != nil {
		log.Warn("calls valkey unavailable; like flow disabled", "err", err)
	}
	if likes != nil {
		defer func() { _ = likes.Close() }()
	}
	decisionWindow := time.Duration(service.IntEnv("DECISION_WINDOW_SECONDS", 120)) * time.Second
	maxCall := time.Duration(service.IntEnv("MAX_CALL_SECONDS", 7200)) * time.Second
	earlyTTL := maxCall + decisionWindow + time.Duration(service.IntEnv("EARLY_SLACK_SECONDS", 300))*time.Second
	var likeStore lifecycle.LikeStore
	if likes != nil {
		likeStore = likes
	}
	lc := &lifecycle.Service{
		Store:          pg,
		Hub:            hub,
		Likes:          likeStore,
		DecisionWindow: decisionWindow,
		EarlyFlagTTL:   earlyTTL,
	}

	if cfg.PrivateKeyPath != "" {
		modAddr := cfg.Peers.Moderation
		modClient, modConn, err := moderationclient.Dial(ctx, modAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("moderation client unavailable", "err", err)
		} else {
			defer modConn.Close()
			lc.Moderation = modClient
		}
	}

	presenceAddr := cfg.Peers.Presence
	var presenceClient presencev1.PresenceServiceClient
	if cfg.PrivateKeyPath != "" {
		pc, presConn, err := callpresence.Dial(ctx, presenceAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("presence client unavailable", "err", err)
		} else {
			defer presConn.Close()
			presenceClient = pc
		}
	}

	chatAddr := cfg.Peers.Chat
	if cfg.PrivateKeyPath != "" {
		chatClient, chatConn, err := chatclient.Dial(ctx, chatAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("chat client unavailable; outbox relay disabled", "err", err)
		} else {
			defer chatConn.Close()
			relay := &outbox.Relay{Store: pg, Chat: chatClient, Log: log}
			go func() {
				ticker := time.NewTicker(500 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						n, err := relay.PublishBatch(ctx)
						if err != nil {
							log.Error("outbox relay", "err", err)
						} else if n > 0 {
							log.Info("outbox published", "count", n)
						}
					}
				}
			}()
		}
	}

	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				n, err := lc.CloseExpiredLikeWindows(ctx)
				if err != nil {
					log.Error("close like windows", "err", err)
				} else if n > 0 {
					log.Info("like windows closed", "count", n)
				}
			}
		}
	}()

	registry, err := grpcauth.LoadRegistry(cfg.RegistryPath)
	if err != nil {
		panic(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(cfg.AllowlistPath)
	if err != nil {
		panic(err)
	}

	opts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
		grpc.ChainStreamInterceptor(grpcauth.StreamServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(opts...)
	srvInst := srv.NewWithLifecycle(lc, hub)
	srvInst.Presence = presenceClient
	ready := health.Combine(health.Named{Name: "postgres", Fn: pg.Ping})
	callsv1.RegisterCallsServiceServer(s, srvInst)
	health.RegisterGRPC(s, ready)

	mux := http.NewServeMux()
	health.Mount(mux, ready)
	httpSrv := &http.Server{Addr: cfg.HTTPAddr, Handler: mux}

	errCh := make(chan error, 2)
	go func() {
		log.Info("grpc listening", "addr", cfg.GRPCAddr)
		errCh <- s.Serve(lis)
	}()
	go func() {
		log.Info("http listening", "addr", cfg.HTTPAddr)
		errCh <- httpSrv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		s.GracefulStop()
		_ = httpSrv.Shutdown(context.Background())
	case err := <-errCh:
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
