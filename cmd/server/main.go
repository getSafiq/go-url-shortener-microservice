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

	"github.com/getSafiq/go-url-shortener-microservice/internal/domain"
	"github.com/getSafiq/go-url-shortener-microservice/internal/handler"
	"github.com/getSafiq/go-url-shortener-microservice/internal/repository"
	"github.com/getSafiq/go-url-shortener-microservice/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	addr := envOr("APP_ADDR", ":8080")
	baseURL := envOr("BASE_URL", "http://localhost:8080")
	dbURL := os.Getenv("DATABASE_URL")
	redisAddr := os.Getenv("REDIS_ADDR")
	redisPass := os.Getenv("REDIS_PASSWORD")

	ctx := context.Background()

	var repo domain.URLRepository
	if dbURL != "" {
		pgRepo, err := repository.NewPostgresRepository(ctx, dbURL)
		if err != nil {
			logger.Error("postgres initialization failed", "error", err)
			os.Exit(1)
		}
		defer pgRepo.Close()
		repo = pgRepo
		logger.Info("connected to PostgreSQL")
	} else {
		repo = repository.NewMemoryRepository()
		logger.Info("using in-memory repository (set DATABASE_URL for PostgreSQL)")
	}

	var cache domain.Cache
	if redisAddr != "" {
		rc, err := repository.NewRedisCache(ctx, redisAddr, redisPass, 0)
		if err != nil {
			logger.Error("redis initialization failed", "error", err)
			os.Exit(1)
		}
		defer func() { _ = rc.Close() }()
		cache = rc
		logger.Info("connected to Redis cache", "addr", redisAddr)
	} else {
		cache = repository.NewMemoryCache()
		logger.Info("using in-memory cache (set REDIS_ADDR for Redis)")
	}

	svc := service.NewShortener(repo, cache, baseURL, 15*time.Minute, logger)
	srv := &http.Server{
		Addr:         addr,
		Handler:      handler.NewRouter(svc),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("url shortener microservice listening", "addr", addr, "docs", baseURL+"/docs")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
			os.Exit(1)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh
	logger.Info("shutdown signal received", "signal", sig.String())

	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
