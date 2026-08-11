package handlers

import (
	"encoding/json"
	"log"
	"strconv"
	"strings"

	"cod-whatsapp-engine/config"
	"cod-whatsapp-engine/services"

	"github.com/gofiber/fiber/v2"
)

type WhatsAppHandler struct {
	cfg            *config.Config
	shopifyService *services.ShopifyService
	waService      *services.WhatsAppService
}

func NewWhatsAppHandler(cfg *config.Config, shopifyService *services.ShopifyService, waService *services.WhatsAppService) *WhatsAppHandler {
	return &WhatsAppHandler{
		cfg:            cfg,
		shopifyService: shopifyService,
		waService:      waService,
	}
}

// VerifyWebhook verifies Meta's webhook challenge during setup
func (h *WhatsAppHandler) VerifyWebhook(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token == h.cfg.MetaVerifyToken {
		return c.Status(fiber.StatusOK).SendString(challenge)
	}

	return c.Status(fiber.StatusForbidden).SendString("Verification failed")
}

// HandleIncomingEvent processes interactive button responses from WhatsApp
func (h *WhatsAppHandler) HandleIncomingEvent(c *fiber.Ctx) error {
	body := c.Body()

	var payload struct {
		Entry []struct {
			Changes []struct {
				Value struct {
					Messages []struct {
						From        string `json:"from"`
						Type        string `json:"type"`
						Interactive struct {
							ButtonReply struct {
								ID    string `json:"id"`
								Title string `json:"title"`
							} `json:"button_reply"`
						} `json:"interactive"`
					} `json:"messages"`
				} `json:"value"`
			} `json:"changes"`
		} `json:"entry"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		return c.Status(fiber.StatusOK).SendString("EVENT_RECEIVED")
	}

	// Safely navigate nested payload
	if len(payload.Entry) > 0 && len(payload.Entry[0].Changes) > 0 {
		messages := payload.Entry[0].Changes[0].Value.Messages
		if len(messages) > 0 {
			msg := messages[0]
			if msg.Type == "interactive" {
				actionID := msg.Interactive.ButtonReply.ID
				senderPhone := msg.From

				log.Printf("\n[BUTTON CLICKED] Customer: %s | Action: %s", senderPhone, actionID)

				// Handle Order Confirmation
				if strings.HasPrefix(actionID, "confirm_") {
					orderIDStr := strings.TrimPrefix(actionID, "confirm_")
					orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
					if err == nil {
						log.Printf("✅ Tagging Order #%d as COD-Confirmed on Shopify...", orderID)
						if err := h.shopifyService.AddOrderTag(orderID, "COD-Confirmed"); err != nil {
							log.Printf("❌ Failed to tag order on Shopify: %v", err)
						} else {
							log.Printf("🎉 Order tagged 'COD-Confirmed' successfully on Shopify!")
							_ = h.waService.SendTextMessage(senderPhone, "Thank you! Your order has been confirmed and is being processed for delivery.")
						}
					}
				}

				// Handle Order Cancellation
				if strings.HasPrefix(actionID, "cancel_") {
					orderIDStr := strings.TrimPrefix(actionID, "cancel_")
					orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
					if err == nil {
						log.Printf("🚫 Tagging Order #%d as COD-Cancelled on Shopify...", orderID)
						if err := h.shopifyService.AddOrderTag(orderID, "COD-Cancelled"); err != nil {
							log.Printf("❌ Failed to tag order on Shopify: %v", err)
						} else {
							log.Printf("🚫 Order tagged 'COD-Cancelled' successfully on Shopify!")
							_ = h.waService.SendTextMessage(senderPhone, "Your order cancellation request has been received. The order will not be shipped.")
						}
					}
				}
			}
		}
	}

	return c.Status(fiber.StatusOK).SendString("EVENT_RECEIVED")
}
