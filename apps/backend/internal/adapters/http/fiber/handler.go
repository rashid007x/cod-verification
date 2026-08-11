// Package fiber is the driving HTTP adapter: it maps Fiber requests to
// DTOs, invokes use cases through their inbound port, and translates
// results back into HTTP responses.
package fiber

import (
	"errors"
	"log/slog"

	"backend/internal/domain"
	"backend/internal/ports"

	"github.com/gofiber/fiber/v2"
)

// Handler holds the inbound port and the webhook secrets needed to
// authenticate requests at the HTTP boundary.
type Handler struct {
	orderUseCase         ports.OrderUseCasePort
	logger               *slog.Logger
	shopifyWebhookSecret string
	metaVerifyToken      string
}

// NewHandler constructs the Fiber HTTP adapter.
func NewHandler(orderUseCase ports.OrderUseCasePort, logger *slog.Logger, shopifyWebhookSecret, metaVerifyToken string) *Handler {
	return &Handler{
		orderUseCase:         orderUseCase,
		logger:               logger,
		shopifyWebhookSecret: shopifyWebhookSecret,
		metaVerifyToken:      metaVerifyToken,
	}
}

// HandleShopifyOrderCreated processes the "order/create" webhook: it
// authenticates the request via HMAC, maps the payload to a domain.Order,
// and dispatches the WhatsApp confirmation workflow.
func (h *Handler) HandleShopifyOrderCreated(c *fiber.Ctx) error {
	body := c.Body()

	signature := c.Get("X-Shopify-Hmac-Sha256")
	if !verifyShopifyHMAC(body, signature, h.shopifyWebhookSecret) {
		return fiber.NewError(fiber.StatusUnauthorized, domain.ErrInvalidWebhookSignature.Error())
	}

	var dto shopifyOrderWebhookDTO
	if err := c.BodyParser(&dto); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, domain.ErrInvalidPayload.Error())
	}

	order := dto.toDomain()

	if err := h.orderUseCase.ProcessOrderCreated(c.Context(), order); err != nil {
		if errors.Is(err, domain.ErrMissingCustomerPhone) {
			h.logger.Warn("order has no usable customer phone number, skipping WhatsApp dispatch",
				slog.Int64("order_id", order.ID))
			return c.Status(fiber.StatusOK).SendString("WEBHOOK_RECEIVED")
		}
		h.logger.Error("failed to process order",
			slog.Int64("order_id", order.ID), slog.Any("error", err))
		return fiber.NewError(fiber.StatusBadGateway, "failed to dispatch whatsapp confirmation")
	}

	return c.Status(fiber.StatusOK).SendString("WEBHOOK_RECEIVED")
}

// VerifyWhatsAppWebhook handles Meta's webhook verification handshake.
func (h *Handler) VerifyWhatsAppWebhook(c *fiber.Ctx) error {
	mode := c.Query("hub.mode")
	token := c.Query("hub.verify_token")
	challenge := c.Query("hub.challenge")

	if mode == "subscribe" && token == h.metaVerifyToken {
		return c.Status(fiber.StatusOK).SendString(challenge)
	}

	return fiber.NewError(fiber.StatusForbidden, "verification failed")
}

// HandleWhatsAppEvent processes interactive button replies from customers.
//
// It always acknowledges with 200 "EVENT_RECEIVED", including on malformed
// payloads or downstream failures: Meta disables a webhook subscription
// after too many non-2xx responses, so processing errors are logged rather
// than surfaced to the caller.
func (h *Handler) HandleWhatsAppEvent(c *fiber.Ctx) error {
	const ack = "EVENT_RECEIVED"

	var dto whatsAppEventDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusOK).SendString(ack)
	}

	actionID, from, ok := dto.interactiveButtonReply()
	if !ok {
		h.logger.Debug("ignored non-interactive whatsapp event", slog.String("reason", dto.ignoredReason()))
		return c.Status(fiber.StatusOK).SendString(ack)
	}

	h.logger.Info("button clicked", slog.String("customer_phone", from), slog.String("action_id", actionID))

	if err := h.orderUseCase.HandleCustomerAction(c.Context(), actionID, from); err != nil {
		h.logger.Error("failed to handle customer action",
			slog.String("action_id", actionID), slog.String("customer_phone", from), slog.Any("error", err))
	}

	return c.Status(fiber.StatusOK).SendString(ack)
}
