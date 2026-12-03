package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/edamasop/auth/auth"
	"github.com/edamasop/auth/internal/config"
	delivery "github.com/edamasop/auth/internal/delivery/http"
	"github.com/edamasop/auth/internal/repository"
	"github.com/edamasop/auth/internal/server"
	"github.com/edamasop/auth/internal/service"
	lokilog "github.com/edamasop/observability/logging"
	"github.com/edamasop/observability/tracing"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sirupsen/logrus"
)

func Run() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg := config.Load()
	log := logrus.New()
	log.SetOutput(os.Stdout)
	if level, err := logrus.ParseLevel(cfg.LogLevel); err == nil {
		log.SetLevel(level)
	}
	if err := cfg.Validate(); err != nil {
		log.WithError(err).Fatal("invalid configuration")
	}

	if cfg.LokiURL != "" {
		hook := lokilog.NewLokiHook(cfg.LokiURL, "auth-service")
		log.AddHook(hook)
		defer hook.Close()
		log.WithField("url", cfg.LokiURL).Info("loki log shipping enabled")
	}

	shutdownTracing, err := tracing.Init(ctx, tracing.Config{
		ServiceName: "auth-service",
		Endpoint:    cfg.TracingEndpoint,
		Environment: cfg.Environment,
	})
	if err != nil {
		log.WithError(err).Warn("tracing initialization failed; continuing without traces")
	} else {
		defer func() {
			shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer shutdownCancel()
			if err := shutdownTracing(shutdownCtx); err != nil {
				log.WithError(err).Warn("tracer shutdown failed")
			}
		}()
		if cfg.TracingEndpoint != "" {
			log.WithField("endpoint", cfg.TracingEndpoint).Info("tracing enabled")
		}
	}

	poolConfig, err := pgxpool.ParseConfig(cfg.PostgresDSN)
	if err != nil {
		log.WithError(err).Fatal("invalid PostgreSQL DSN")
	}
	poolConfig.ConnConfig.Tracer = tracing.NewPGXTracer()
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		log.WithError(err).Fatal("connect to postgres")
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.WithError(err).Fatal("ping postgres")
	}

	manager := auth.NewManager(cfg.JWTSecret, cfg.JWTTTL)
	repos := repository.New(pool)
	entry := logrus.NewEntry(log)
	authService := service.NewAuth(manager, repos.User, entry)
	if err := authService.SeedAdmin(ctx, cfg.AdminEmail, cfg.AdminPassword); err != nil {
		log.WithError(err).Warn("could not seed bootstrap admin")
	}

	handler := delivery.NewAuthHandler(authService)
	router := delivery.NewRouter(handler, manager, delivery.Probes{DB: pool, Started: time.Now()})
	svr := server.New(cfg, router)
	serverErr := make(chan error, 1)
	go func() {
		log.WithField("port", cfg.Port).Info("auth-service started")
		serverErr <- svr.Run()
	}()

	select {
	case <-ctx.Done():
		log.Info("shutdown signal received")
	case err := <-serverErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.WithError(err).Error("server stopped unexpectedly")
		}
	}
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := svr.Shutdown(shutdownCtx); err != nil {
		log.WithError(err).Error("graceful shutdown failed")
	}
	log.Info("shutdown complete")
}
