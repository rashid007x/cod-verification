package fiber

import "github.com/gofiber/fiber/v2"

// RegisterRoutes wires the health check and webhook endpoints onto app.
func RegisterRoutes(app *fiber.App, h *Handler) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"status":  "ok",
			"message": "COD WhatsApp Engine is running",
		})
	})

	app.Post("/webhooks/shopify/order-created", h.HandleShopifyOrderCreated)
	app.Get("/webhooks/whatsapp", h.VerifyWhatsAppWebhook)
	app.Post("/webhooks/whatsapp", h.HandleWhatsAppEvent)
}
