package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	identityv1 "github.com/parity/parity/gen/go/parity/identity/v1"
	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/grpcauth"
	"github.com/parity/parity/pkg/service/health"
	"github.com/parity/parity/pkg/usertoken"
	"github.com/parity/parity/services/identity/internal/chat"
	"github.com/parity/parity/services/identity/internal/httpapi"
	"github.com/parity/parity/services/identity/internal/mailer"
	"github.com/parity/parity/services/identity/internal/profiles"
	"github.com/parity/parity/services/identity/internal/refresh"
	"github.com/parity/parity/services/identity/internal/server"
	"github.com/parity/parity/services/identity/internal/store"
	idwebauthn "github.com/parity/parity/services/identity/internal/webauthn"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/grpc"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	idCfg, err := service.Load[service.IdentityConfig](service.OSEnv{})
	if err != nil {
		panic(err)
	}
	cfg := idCfg.FlatConfig()
	log := service.NewLogger(cfg.LogLevel)
	shutdown, err := service.InitTracing(ctx, cfg.ServiceName, cfg.OTelEndpoint)
	if err != nil {
		panic(err)
	}
	defer func() { _ = shutdown(context.Background()) }()

	dbURL := service.DatabaseURLOr(cfg, "postgres://identity:identity@127.0.0.1:5432/identity_db?sslmode=disable")
	pg, err := store.NewPostgres(ctx, dbURL)
	if err != nil {
		panic(err)
	}
	defer pg.Close()

	jwtPath := service.EffectiveJWTPrivateKey(idCfg)
	signer, err := usertoken.LoadSigner(jwtPath, 5*time.Minute)
	if err != nil {
		panic(err)
	}
	verifier, err := usertoken.LoadVerifierFromPrivate(jwtPath)
	if err != nil {
		panic(err)
	}

	if idCfg.WebAuthnRPID != "" {
		_ = os.Setenv("PARITY_WEBAUTHN_RP_ID", idCfg.WebAuthnRPID)
	}
	if idCfg.WebAuthnOrigin != "" {
		_ = os.Setenv("PARITY_WEBAUTHN_ORIGIN", idCfg.WebAuthnOrigin)
	}
	wa, err := idwebauthn.NewProvider(pg)
	if err != nil {
		panic(err)
	}
	refreshSvc := &refresh.Service{Store: pg, TTL: 30 * 24 * time.Hour}
	var profClient *profiles.Client
	profAddr := cfg.Peers.Profiles
	if cfg.PrivateKeyPath != "" {
		pc, profConn, err := profiles.Dial(ctx, profAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("profiles client unavailable", "err", err)
		} else {
			defer profConn.Close()
			profClient = pc
		}
	}
	var chatClient *chat.Client
	chatAddr := cfg.Peers.Chat
	if cfg.PrivateKeyPath != "" {
		cc, chatConn, err := chat.Dial(ctx, chatAddr, cfg.PrivateKeyPath)
		if err != nil {
			log.Warn("chat client unavailable", "err", err)
		} else {
			defer chatConn.Close()
			chatClient = cc
		}
	}
	var googleCfg *oauth2.Config
	if idCfg.GoogleClientID != "" && idCfg.GoogleClientSecret != "" {
		redirect := strings.TrimRight(idCfg.AppOrigin, "/") + "/v1/auth/google/callback"
		googleCfg = &oauth2.Config{
			ClientID:     idCfg.GoogleClientID,
			ClientSecret: idCfg.GoogleClientSecret,
			RedirectURL:  redirect,
			Scopes:       []string{"openid", "email", "profile"},
			Endpoint:     google.Endpoint,
		}
	}
	api := &httpapi.API{
		Store: pg, Refresh: refreshSvc, Signer: signer, Verifier: verifier, WebAuthn: wa,
		Profiles: profClient, Chat: chatClient, Google: googleCfg,
		Mailer: mailer.New(idCfg.SMTPHost, idCfg.SMTPPort, idCfg.SMTPUser, idCfg.SMTPPass, idCfg.SMTPFrom, log),
		AppOrigin: idCfg.AppOrigin, Log: log,
	}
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
		Handler: httpapi.CORSMiddleware(idCfg.CORSOrigins, mux),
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
