package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"
	"time"

	"backend/config"
	fiberadapter "backend/internal/adapters/http/fiber"
	"backend/internal/adapters/messaging/meta"
	"backend/internal/adapters/platforms/shopify"
	"backend/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load configuration: %v", err)
	}

	shopifyClient := shopify.NewClient(cfg.ShopifyStoreDomain, cfg.ShopifyAdminAccessToken)
	metaClient := meta.NewClient(cfg.MetaAccessToken, cfg.MetaPhoneNumberID)

	orderUseCase := usecase.NewOrderUseCase(shopifyClient, metaClient)

	handler := fiberadapter.NewHandler(orderUseCase, cfg.ShopifyWebhookSecret, cfg.MetaVerifyToken)

	app := fiber.New(fiber.Config{
		AppName: "COD WhatsApp Engine",
	})
	app.Use(logger.New())

	fiberadapter.RegisterRoutes(app, handler)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("🚀 server running on port %s", cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Printf("server stopped: %v", err)
		}
	}()

	<-ctx.Done()
	stop()
	log.Println("shutdown signal received, draining connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Fatalf("graceful shutdown failed: %v", err)
	}

	log.Println("server shut down cleanly")
}
