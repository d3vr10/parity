package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	profilesv1 "github.com/parity/parity/gen/go/parity/profiles/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/profiles/internal/clients"
	"github.com/parity/parity/services/profiles/internal/server"
	"github.com/parity/parity/services/profiles/internal/store"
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

	dbURL := service.DatabaseURLOr(cfg, "postgres://profiles:profiles@127.0.0.1:5432/profiles_db?sslmode=disable")
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	vis := &server.Visibility{}
	var matchC *clients.Matching
	var callsC *clients.Calls
	if cfg.PrivateKeyPath != "" {
		chatAddr := cfg.Peers.Chat
		modAddr := cfg.Peers.Moderation
		matchingAddr := cfg.Peers.Matching
		callsAddr := cfg.Peers.Calls
		chatC, chatConn, err := clients.DialChat(ctx, chatAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("chat client unavailable", "err", err)
		} else {
			defer chatConn.Close()
			vis.Chat = chatC
		}
		modC, modConn, err := clients.DialModeration(ctx, modAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("moderation client unavailable", "err", err)
		} else {
			defer modConn.Close()
			vis.Moderation = modC
		}
		mc, mConn, err := clients.DialMatching(ctx, matchingAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("matching client unavailable", "err", err)
		} else {
			defer mConn.Close()
			matchC = mc
		}
		cc, cConn, err := clients.DialCalls(ctx, callsAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("calls client unavailable", "err", err)
		} else {
			defer cConn.Close()
			callsC = cc
		}
	}

	registry, err := grpcauth.LoadRegistry(cfg.RegistryPath)
	if err != nil {
		panic(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(cfg.AllowlistPath)
	if err != nil {
		panic(err)
	}
	opts := []grpc.ServerOption{
		grpc.UnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}

	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(opts...)
	profilesv1.RegisterProfilesServiceServer(s, &server.GRPC{Store: pg, Visibility: vis, Matching: matchC, Calls: callsC})
	health.RegisterGRPC(s)

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := pg.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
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
