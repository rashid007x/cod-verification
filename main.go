package main

import (
	"fmt"
	"log"

	"cod-whatsapp-engine/config"
	"cod-whatsapp-engine/handlers"
	"cod-whatsapp-engine/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	// 1. Load configuration
	cfg := config.LoadConfig()

	// 2. Initialize Services
	waService := services.NewWhatsAppService(cfg)
	shopifyService := services.NewShopifyService(cfg)

	// 3. Initialize Handlers
	shopifyHandler := handlers.NewShopifyHandler(cfg, waService)
	waHandler := handlers.NewWhatsAppHandler(cfg, shopifyService, waService)

	// 4. Initialize Fiber app
	app := fiber.New(fiber.Config{
		AppName: "COD WhatsApp Engine",
	})

	app.Use(logger.New())

	// Health check endpoint
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ok",
			"message": "COD WhatsApp Engine is running",
		})
	})

	// Webhook Routes
	app.Post("/webhooks/shopify/order-created", shopifyHandler.HandleOrderCreate)
	app.Get("/webhooks/whatsapp", waHandler.VerifyWebhook)
	app.Post("/webhooks/whatsapp", waHandler.HandleIncomingEvent)

	// 5. Start Server
	port := fmt.Sprintf(":%s", cfg.Port)
	log.Printf("🚀 Server running on port %s", cfg.Port)
	if err := app.Listen(port); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
