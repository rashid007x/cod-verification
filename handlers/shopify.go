package handlers

import (
	"encoding/json"
	"fmt"
	"log"

	"cod-whatsapp-engine/config"
	"cod-whatsapp-engine/services"
	"cod-whatsapp-engine/utils"

	"github.com/gofiber/fiber/v2"
)

type ShopifyHandler struct {
	cfg       *config.Config
	waService *services.WhatsAppService
}

func NewShopifyHandler(cfg *config.Config, waService *services.WhatsAppService) *ShopifyHandler {
	return &ShopifyHandler{
		cfg:       cfg,
		waService: waService,
	}
}

type ShopifyOrderWebhook struct {
	ID                  int64    `json:"id"`
	Name                string   `json:"name"`
	TotalPrice          string   `json:"total_price"`
	Currency            string   `json:"currency"`
	Gateway             string   `json:"gateway"`
	PaymentGatewayNames []string `json:"payment_gateway_names"`
	Phone               string   `json:"phone"`
	Customer            struct {
		Phone string `json:"phone"`
	} `json:"customer"`
	ShippingAddress struct {
		Phone string `json:"phone"`
	} `json:"shipping_address"`
	BillingAddress struct {
		Phone string `json:"phone"`
	} `json:"billing_address"`
}

func (h *ShopifyHandler) HandleOrderCreate(c *fiber.Ctx) error {
	body := c.Body()

	// 1. Verify HMAC Signature
	signature := c.Get("X-Shopify-Hmac-Sha256")
	if !utils.VerifyShopifyHMAC(body, signature, h.cfg.ShopifyWebhookSecret) {
		log.Println("❌ Invalid Shopify HMAC signature")
		return c.Status(fiber.StatusUnauthorized).SendString("Invalid HMAC Signature")
	}

	// 2. Parse Order Payload
	var order ShopifyOrderWebhook
	if err := json.Unmarshal(body, &order); err != nil {
		log.Printf("❌ Failed to parse Shopify order payload: %v\n", err)
		return c.Status(fiber.StatusBadRequest).SendString("Invalid Payload")
	}

	// 3. Extract Customer Phone Number
	phone := order.Phone
	if phone == "" {
		phone = order.Customer.Phone
	}
	if phone == "" {
		phone = order.ShippingAddress.Phone
	}
	if phone == "" {
		phone = order.BillingAddress.Phone
	}

	formattedPhone := utils.FormatPhoneNumber(phone)

	fmt.Printf("\n[COD ORDER DETECTED] Order ID: %d | Name: %s | Phone: %s\n", order.ID, order.Name, formattedPhone)

	// 4. Trigger WhatsApp Interactive Message
	if formattedPhone != "" {
		payload := services.OrderPayload{
			ID:         order.ID,
			Name:       order.Name,
			TotalPrice: order.TotalPrice,
			Currency:   order.Currency,
			Phone:      formattedPhone,
		}

		if err := h.waService.SendInteractiveConfirmation(payload); err != nil {
			log.Printf("❌ Failed to send WhatsApp message: %v\n", err)
		} else {
			fmt.Println("🚀 WhatsApp confirmation message sent successfully!")
		}
	} else {
		log.Println("⚠️ No valid customer phone number found on order. Skipping WhatsApp message.")
	}

	return c.Status(fiber.StatusOK).SendString("WEBHOOK_RECEIVED")
}
