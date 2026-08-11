package ports

import (
	"context"

	"backend/internal/domain"
)

// OrderUseCasePort is the inbound contract exposing the application's core
// workflows to driving adapters (e.g. the Fiber HTTP layer).
type OrderUseCasePort interface {
	// ProcessOrderCreated handles a newly created COD order by dispatching
	// an interactive WhatsApp confirmation to the customer.
	ProcessOrderCreated(ctx context.Context, order domain.Order) error

	// HandleCustomerAction processes a customer's confirm/cancel decision
	// received via a WhatsApp interactive button reply.
	HandleCustomerAction(ctx context.Context, actionID string, customerPhone string) error
}
