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
	"github.com/parity/parity/services/profiles/internal/blob"
	"github.com/parity/parity/services/profiles/internal/clients"
	"github.com/parity/parity/services/profiles/internal/server"
	"github.com/parity/parity/services/profiles/internal/store"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pcfg, err := service.Load[service.ProfilesConfig](service.OSEnv{})
	if err != nil {
		panic(err)
	}
	cfg := pcfg.FlatConfig()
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
	var blobs *blob.Store
	if pcfg.S3AccessKey != "" && pcfg.S3SecretKey != "" {
		st, err := blob.New(pcfg.S3Endpoint, pcfg.S3AccessKey, pcfg.S3SecretKey, pcfg.S3Bucket, pcfg.S3Region, pcfg.S3UseSSL)
		if err != nil {
			log.Warn("object store client", "err", err)
		} else {
			blobs = st
			if err := blobs.EnsureBucket(ctx); err != nil {
				log.Warn("ensure avatar bucket", "err", err)
			}
		}
	} else {
		log.Warn("object store credentials missing; avatars disabled")
	}

	s := grpc.NewServer(opts...)
	profilesv1.RegisterProfilesServiceServer(s, &server.GRPC{
		Store: pg, Visibility: vis, Matching: matchC, Calls: callsC,
		Blobs: blobs, DayLimit: pcfg.AvatarDayLimit, WeekLimit: pcfg.AvatarWeekLimit,
	})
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
