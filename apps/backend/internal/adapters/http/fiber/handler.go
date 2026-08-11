// Package fiber is the driving HTTP adapter: it maps Fiber requests to
// DTOs, invokes use cases through their inbound port, and translates
// results back into HTTP responses.
package fiber

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"backend/internal/domain"
	"backend/internal/ports"

	"github.com/gofiber/fiber/v2"
)

// backgroundProcessTimeout bounds how long a single webhook's background
// processing (its Shopify/Meta API calls) may run before being abandoned.
const backgroundProcessTimeout = 30 * time.Second

// dedupTTL is how long a webhook delivery ID is remembered for duplicate
// detection. Shopify/Meta redeliver webhooks that don't receive a timely
// ack, so this only needs to outlast their retry window.
const dedupTTL = 24 * time.Hour

// Handler holds the inbound port and the webhook secrets needed to
// authenticate requests at the HTTP boundary.
type Handler struct {
	orderUseCase         ports.OrderUseCasePort
	logger               *slog.Logger
	shopifyWebhookSecret string
	metaVerifyToken      string
	dedup                *dedupStore
	background           sync.WaitGroup
}

// NewHandler constructs the Fiber HTTP adapter.
func NewHandler(orderUseCase ports.OrderUseCasePort, logger *slog.Logger, shopifyWebhookSecret, metaVerifyToken string) *Handler {
	return &Handler{
		orderUseCase:         orderUseCase,
		logger:               logger,
		shopifyWebhookSecret: shopifyWebhookSecret,
		metaVerifyToken:      metaVerifyToken,
		dedup:                newDedupStore(dedupTTL),
	}
}

// runInBackground processes a webhook's side effects (its calls to
// Shopify/Meta) after the HTTP response has already been sent, so a slow
// or rate-limited upstream API never delays the webhook acknowledgment.
//
// fn must not reference the originating *fiber.Ctx or any value derived
// from it (e.g. c.Context()): fasthttp returns the ctx to a pool the
// instant the handler returns, so using it from a goroutine that outlives
// the handler would race with a later, unrelated request reusing the same
// underlying memory. Callers must extract everything fn needs into plain
// Go values first.
func (h *Handler) runInBackground(fn func(ctx context.Context)) {
	h.background.Add(1)
	go func() {
		defer h.background.Done()
		ctx, cancel := context.WithTimeout(context.Background(), backgroundProcessTimeout)
		defer cancel()
		fn(ctx)
	}()
}

// Shutdown waits for in-flight background webhook processing to finish, so
// a deploy or restart doesn't silently drop work that was already
// acknowledged to Shopify/Meta. It returns early if ctx is done first.
func (h *Handler) Shutdown(ctx context.Context) {
	done := make(chan struct{})
	go func() {
		h.background.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-ctx.Done():
		h.logger.Warn("shutdown timed out waiting for in-flight webhook processing")
	}
}

// HandleShopifyOrderCreated processes the "order/create" webhook: it
// authenticates the request via HMAC, maps the payload to a domain.Order,
// and dispatches the WhatsApp confirmation workflow.
//
// The actual dispatch runs in the background so this handler acknowledges
// Shopify immediately, regardless of how long the Meta API call takes:
// Shopify redelivers webhooks that don't receive a timely response, and a
// redelivery here would mean sending the customer a duplicate confirmation
// prompt. The X-Shopify-Webhook-Id header is deduplicated for the same
// reason, covering redeliveries that happen anyway (e.g. a lost response).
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

	webhookID := c.Get("X-Shopify-Webhook-Id")
	if h.dedup.seenBefore(webhookID) {
		h.logger.Info("duplicate shopify webhook delivery ignored",
			slog.String("webhook_id", webhookID), slog.Int64("order_id", order.ID))
		return c.Status(fiber.StatusOK).SendString("WEBHOOK_RECEIVED")
	}

	h.runInBackground(func(ctx context.Context) {
		if err := h.orderUseCase.ProcessOrderCreated(ctx, order); err != nil {
			if errors.Is(err, domain.ErrMissingCustomerPhone) {
				h.logger.Warn("order has no usable customer phone number, skipping WhatsApp dispatch",
					slog.Int64("order_id", order.ID))
				return
			}
			h.logger.Error("failed to process order",
				slog.Int64("order_id", order.ID), slog.Any("error", err))
		}
	})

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
// It always acknowledges with 200 "EVENT_RECEIVED" immediately, including
// on malformed payloads or downstream failures: Meta disables a webhook
// subscription after too many non-2xx responses, and redelivers on slow
// responses, which combined with the button staying clickable could
// reprocess the same click. The WhatsApp message ID is deduplicated for
// the same reason, covering redeliveries that happen anyway.
func (h *Handler) HandleWhatsAppEvent(c *fiber.Ctx) error {
	const ack = "EVENT_RECEIVED"

	var dto whatsAppEventDTO
	if err := c.BodyParser(&dto); err != nil {
		return c.Status(fiber.StatusOK).SendString(ack)
	}

	actionID, from, messageID, ok := dto.interactiveButtonReply()
	if !ok {
		h.logger.Debug("ignored non-interactive whatsapp event", slog.String("reason", dto.ignoredReason()))
		return c.Status(fiber.StatusOK).SendString(ack)
	}

	if h.dedup.seenBefore(messageID) {
		h.logger.Info("duplicate whatsapp event ignored",
			slog.String("message_id", messageID), slog.String("action_id", actionID))
		return c.Status(fiber.StatusOK).SendString(ack)
	}

	h.logger.Info("button clicked", slog.String("customer_phone", from), slog.String("action_id", actionID))

	h.runInBackground(func(ctx context.Context) {
		if err := h.orderUseCase.HandleCustomerAction(ctx, actionID, from); err != nil {
			h.logger.Error("failed to handle customer action",
				slog.String("action_id", actionID), slog.String("customer_phone", from), slog.Any("error", err))
		}
	})

	return c.Status(fiber.StatusOK).SendString(ack)
}
