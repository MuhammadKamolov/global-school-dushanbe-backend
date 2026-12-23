package app

import (
	"context"
	"errors"
	"fmt"
	"global/internal/config"
	"global/internal/handler"
	"global/internal/repository"
	"global/internal/repository/sqlc"
	"global/internal/service"
	"global/pkg/logger"
	"global/pkg/postgres"
	"global/pkg/redis"
	"global/pkg/telegram"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	log, closeLog, err := logger.New(logger.Config{
		Env:   cfg.App.Env,
		Level: cfg.App.LogLevel,
		File:  cfg.App.LogFile,
	})
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}

	defer closeLog()
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := postgres.New(ctx, postgres.Config{
		User:     cfg.DB.User,
		Password: cfg.DB.Password,
		Host:     cfg.DB.Host,
		Port:     cfg.DB.Port,
		Name:     cfg.DB.Name,
		SSLMode:  cfg.DB.SSLMode,
	})
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}

	defer pool.Close()

	redisClient, err := redis.New(ctx, redis.Config{
		Host:     cfg.Redis.Host,
		Port:     cfg.Redis.Port,
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})
	if err != nil {
		return fmt.Errorf("init redis: %w", err)
	}

	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.Error("failed to close redis", "error", err)
		}
	}()

	tg := telegram.New(cfg.Telegram.BotToken, cfg.Telegram.ChatID)

	q := sqlc.New(pool)
	repos := repository.New(q, redisClient, cfg.Session.TTL)
	services := service.New(repos, tg)

	server := &http.Server{
		Addr:         cfg.Server.Port,
		Handler:      handler.NewRouter(services, cfg.CORS.AllowedOrigins),
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	return serve(ctx, server, cfg.Server.ShutdownTimeout)
}

func serve(ctx context.Context, server *http.Server, shutdownTimeout time.Duration) error {
	serverErrors := make(chan error, 1)

	go func() {
		slog.Info("server starting", "addr", server.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErrors <- fmt.Errorf("server error: %w", err)
		}
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if shutDownErr := server.Shutdown(shutdownCtx); shutDownErr != nil {
		closeErr := server.Close()
		return fmt.Errorf("could not stop server gracefully: %w", errors.Join(shutDownErr, closeErr))
	}

	slog.Info("server stopped gracefully")

	return nil
}
