package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/vikram-towers/hotel-management/internal/audit"
	"github.com/vikram-towers/hotel-management/internal/billing"
	"github.com/vikram-towers/hotel-management/internal/guest"
	"github.com/vikram-towers/hotel-management/internal/housekeeping"
	"github.com/vikram-towers/hotel-management/internal/identity"
	"github.com/vikram-towers/hotel-management/internal/reporting"
	"github.com/vikram-towers/hotel-management/internal/reservation"
	"github.com/vikram-towers/hotel-management/internal/room"
	"github.com/vikram-towers/hotel-management/internal/stay"
	"github.com/vikram-towers/hotel-management/platform/config"
	"github.com/vikram-towers/hotel-management/platform/database"
	"github.com/vikram-towers/hotel-management/platform/httpserver"
	"github.com/vikram-towers/hotel-management/platform/logger"
	"github.com/vikram-towers/hotel-management/platform/security"
)

var version = "0.1.0-dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "startup error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.New(cfg.LogLevel, cfg.AppEnv)
	log.Info("starting vikram-towers api", "env", cfg.AppEnv, "version", version, "port", cfg.Port)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	defer pool.Close()

	jwtManager, err := security.NewJWTManager(cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	if err != nil {
		return fmt.Errorf("init jwt manager: %w", err)
	}

	auditMod := audit.NewModule(pool.Pool)
	identityMod := identity.NewModule(pool.Pool, jwtManager, auditMod.Recorder)
	roomMod := room.NewModule(pool.Pool, jwtManager)
	guestMod := guest.NewModule(pool.Pool, jwtManager)
	reservationMod := reservation.NewModule(pool.Pool, jwtManager, auditMod.Recorder)
	stayMod := stay.NewModule(pool.Pool, jwtManager, auditMod.Recorder)
	housekeepingMod := housekeeping.NewModule(pool.Pool, jwtManager)
	billingMod := billing.NewModule(pool.Pool, jwtManager, auditMod.Recorder)
	reportingMod := reporting.NewModule(pool.Pool, jwtManager)

	router := httpserver.NewRouter(httpserver.Dependencies{
		Config:    cfg,
		Logger:    log,
		Readiness: pool,
		Version:   version,
		RegisterAPIRoutes: func(api chi.Router) {
			identityMod.RegisterRoutes(api)
			roomMod.RegisterRoutes(api)
			guestMod.RegisterRoutes(api)
			reservationMod.RegisterRoutes(api)
			stayMod.RegisterRoutes(api)
			housekeepingMod.RegisterRoutes(api)
			billingMod.RegisterRoutes(api)
			reportingMod.RegisterRoutes(api)
		},
	})

	srv := httpserver.NewHTTPServer(cfg, router)

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", "addr", srv.Addr)
		if listenErr := srv.ListenAndServe(); listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			errCh <- listenErr
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("graceful shutdown: %w", err)
		}
		log.Info("http server stopped cleanly")
		return nil
	case err := <-errCh:
		return err
	}
}
