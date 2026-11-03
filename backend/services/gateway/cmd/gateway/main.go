package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/services/gateway/internal/calls"
	gwid "github.com/parity/parity/services/gateway/internal/identity"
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

	mux := http.NewServeMux()
	mux.Handle("/healthz", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.Handle("/readyz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := health.DialGRPCHealth(r.Context(), cfg.CallsGRPCAddr); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		if err := health.DialGRPCHealth(r.Context(), cfg.IdentityGRPCAddr); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.Handle("/ws", &gws.Handler{Calls: callsClient, Identity: identityClient, Log: log})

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
