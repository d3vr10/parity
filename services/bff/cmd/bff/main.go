package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/parity/parity/pkg/service"
	"github.com/parity/parity/pkg/service/health"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	cfg, err := service.LoadConfig()
	if err != nil {
		panic(err)
	}
	log := service.NewLogger(cfg.LogLevel)
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: health.HTTPHandler(nil)}
	go func() {
		log.Info("http listening", "addr", cfg.HTTPAddr, "service", cfg.ServiceName)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("http server", "err", err)
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	_ = srv.Shutdown(context.Background())
}
