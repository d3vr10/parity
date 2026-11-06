package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/pkg/usertoken"
	"github.com/parity/parity/services/identity/internal/httpapi"
	"github.com/parity/parity/services/identity/internal/profiles"
	"github.com/parity/parity/services/identity/internal/refresh"
	"github.com/parity/parity/services/identity/internal/server"
	"github.com/parity/parity/services/identity/internal/store"
	idwebauthn "github.com/parity/parity/services/identity/internal/webauthn"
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

	dbURL := os.Getenv("PARITY_DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://identity:identity@127.0.0.1:5432/identity_db?sslmode=disable"
	}
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	jwtPath := os.Getenv("PARITY_USER_JWT_PRIVATE_KEY")
	if jwtPath == "" {
		jwtPath = os.Getenv("PARITY_SERVICE_PRIVATE_KEY")
	}
	signer, err := usertoken.LoadSigner(jwtPath, 5*time.Minute)
	if err != nil {
		panic(err)
	}
	verifier, err := usertoken.LoadVerifierFromPrivate(jwtPath)
	if err != nil {
		panic(err)
	}

	wa, err := idwebauthn.NewProvider(pg)
	if err != nil {
		panic(err)
	}
	refreshSvc := &refresh.Service{Store: pg, TTL: 30 * 24 * time.Hour}
	var profClient *profiles.Client
	profAddr := os.Getenv("PARITY_PROFILES_GRPC_ADDR")
	if profAddr == "" {
		profAddr = "127.0.0.1:50055"
	}
	if cfg.PrivateKeyPath != "" {
		pc, profConn, err := profiles.Dial(ctx, profAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("profiles client unavailable", "err", err)
		} else {
			defer profConn.Close()
			profClient = pc
		}
	}
	api := &httpapi.API{Store: pg, Refresh: refreshSvc, Signer: signer, Verifier: verifier, WebAuthn: wa, Profiles: profClient}
	grpcSrv := &server.GRPC{Store: pg, Verifier: verifier}

	registry, err := grpcauth.LoadRegistry(cfg.RegistryPath)
	if err != nil {
		panic(err)
	}
	allowlist, err := grpcauth.LoadAllowlist(cfg.AllowlistPath)
	if err != nil {
		panic(err)
	}
	grpcOpts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(grpcauth.UnaryServerInterceptor(cfg.ServiceName, registry, allowlist)),
	}
	lis, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		panic(err)
	}
	s := grpc.NewServer(grpcOpts...)
	identityv1.RegisterIdentityServiceServer(s, grpcSrv)
	health.RegisterGRPC(s)

	mux := http.NewServeMux()
	mux.Handle("/healthz", http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.Handle("/readyz", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := pg.Ping(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	}))
	mux.Handle("/", api.Router())

	httpSrv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: httpapi.CORSMiddleware(os.Getenv("PARITY_CORS_ORIGINS"), mux),
	}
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
