// Package ports declares the contracts (interfaces) that decouple the
// application core from external frameworks and third-party APIs.
package ports

import (
	"context"

	"backend/internal/domain"
)

// EcomPlatformPort is the outbound contract for mutating order state on the
// e-commerce platform (e.g. Shopify). Adapters implement this interface.
type EcomPlatformPort interface {
	AddOrderTag(ctx context.Context, orderID int64, tag string) error
	GetOrderStatus(ctx context.Context, orderID int64) (domain.OrderStatus, error)
}

// MessagingServicePort is the outbound contract for customer-facing
// messaging (e.g. WhatsApp). Adapters implement this interface.
type MessagingServicePort interface {
	SendInteractiveConfirmation(ctx context.Context, order domain.Order) error
	SendTextMessage(ctx context.Context, to string, text string) error
}
