package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/DouDOU-start/airgate-market/internal/config"
	"github.com/DouDOU-start/airgate-market/internal/coreclient"
	"github.com/DouDOU-start/airgate-market/internal/cryptox"
	"github.com/DouDOU-start/airgate-market/internal/httpapi"
	"github.com/DouDOU-start/airgate-market/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config_load_failed", "error", err)
		os.Exit(1)
	}
	gin.SetMode(cfg.Mode)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dataStore, err := store.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Error("database_open_failed", "error", err)
		os.Exit(1)
	}
	defer dataStore.Close()
	if err := dataStore.Migrate(ctx); err != nil {
		slog.Error("database_migrate_failed", "error", err)
		os.Exit(1)
	}
	cipher, err := cryptox.New(cfg.EncryptionKey)
	if err != nil {
		slog.Error("cipher_init_failed", "error", err)
		os.Exit(1)
	}
	core := coreclient.New(cfg.CoreURL, cfg.CoreAuthorizeURL, cfg.OAuthClientID, cfg.OAuthClientSecret, cfg.OAuthRedirectURL)
	api, err := httpapi.New(cfg, dataStore, cipher, core)
	if err != nil {
		slog.Error("http_server_init_failed", "error", err)
		os.Exit(1)
	}

	server := &http.Server{
		Addr:              cfg.Address,
		Handler:           api.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}
	go api.CleanupLoop(ctx)
	go func() {
		slog.Info("market_started", "address", cfg.Address, "core_url", cfg.CoreURL, "core_authorize_url", cfg.CoreAuthorizeURL)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("http_server_failed", "error", err)
			stop()
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http_shutdown_failed", "error", err)
	}
}
