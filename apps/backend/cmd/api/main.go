package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"backend/config"
	fiberadapter "backend/internal/adapters/http/fiber"
	"backend/internal/adapters/logging"
	"backend/internal/adapters/messaging/meta"
	"backend/internal/adapters/platforms/shopify"
	"backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", slog.Any("error", err))
		os.Exit(1)
	}

	logger := logging.New(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	shopifyClient := shopify.NewClient(cfg.ShopifyStoreDomain, cfg.ShopifyAdminAccessToken)
	metaClient := meta.NewClient(cfg.MetaAccessToken, cfg.MetaPhoneNumberID)

	orderUseCase := usecase.NewOrderUseCase(shopifyClient, metaClient)

	handler := fiberadapter.NewHandler(orderUseCase, logger, cfg.ShopifyWebhookSecret, cfg.MetaVerifyToken)

	app := fiber.New(fiber.Config{
		AppName: "COD WhatsApp Engine",
	})
	app.Use(fiberadapter.RequestLogger(logger))

	fiberadapter.RegisterRoutes(app, handler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("server starting", slog.String("port", cfg.Port))
		if err := app.Listen(":" + cfg.Port); err != nil {
			logger.Error("server stopped", slog.Any("error", err))
		}
	}()

	<-ctx.Done()
	stop()
	logger.Info("shutdown signal received, draining connections...")

	// The budget must cover both draining in-flight HTTP connections and
	// waiting for background webhook processing (bounded by
	// backgroundProcessTimeout in the fiber adapter), since a deploy
	// platform's own stop grace period should be configured to exceed this.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", slog.Any("error", err))
		os.Exit(1)
	}

	handler.Shutdown(shutdownCtx)

	logger.Info("server shut down cleanly")
}
