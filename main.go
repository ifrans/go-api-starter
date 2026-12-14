package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"example.com/go-api-starter/internal/boot"
	"example.com/go-api-starter/internal/cmd"
	"example.com/go-api-starter/internal/infrastructure"
	"example.com/go-api-starter/internal/infrastructure/logger"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer stop()
	cfg, err := boot.Init(ctx)
	if err != nil {
		return err
	}
	logger.Configure(os.Stdout, cfg.Log, cfg.Env)
	resources, err := infrastructure.Open(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := resources.Close(); err != nil {
			slog.Error("resource cleanup failed")
		}
	}()
	slog.Info("starting server", "address", cfg.Server.Address, "postgres", resources.DB != nil, "redis", resources.Redis != nil)
	return cmd.Run(ctx, cfg, resources)
}
