// Package usecase implements the application's core business workflows.
// It depends only on domain types and outbound port interfaces, never on
// concrete adapters.
package usecase

import (
	"context"
	"fmt"

	"backend/internal/domain"
	"backend/internal/ports"
)

// OrderUseCase implements ports.OrderUseCasePort.
type OrderUseCase struct {
	ecomPlatform ports.EcomPlatformPort
	messaging    ports.MessagingServicePort
}

// NewOrderUseCase wires the use case with its outbound dependencies.
func NewOrderUseCase(ecomPlatform ports.EcomPlatformPort, messaging ports.MessagingServicePort) *OrderUseCase {
	return &OrderUseCase{
		ecomPlatform: ecomPlatform,
		messaging:    messaging,
	}
}

var _ ports.OrderUseCasePort = (*OrderUseCase)(nil)

// ProcessOrderCreated dispatches an interactive WhatsApp confirmation
// prompt for a newly created COD order.
func (uc *OrderUseCase) ProcessOrderCreated(ctx context.Context, order domain.Order) error {
	if order.Customer.Phone == "" {
		return domain.ErrMissingCustomerPhone
	}

	if err := uc.messaging.SendInteractiveConfirmation(ctx, order); err != nil {
		return fmt.Errorf("send interactive confirmation: %w", err)
	}

	return nil
}

// HandleCustomerAction applies a customer's confirm/cancel decision: it tags
// the order on the e-commerce platform and sends a follow-up text message.
func (uc *OrderUseCase) HandleCustomerAction(ctx context.Context, actionID string, customerPhone string) error {
	action, orderID, err := domain.ParseCustomerAction(actionID)
	if err != nil {
		return err
	}

	status := action.ResultingStatus()
	if err := uc.ecomPlatform.AddOrderTag(ctx, orderID, status.ShopifyTag()); err != nil {
		return fmt.Errorf("tag order %d as %s: %w", orderID, status.ShopifyTag(), err)
	}

	if err := uc.messaging.SendTextMessage(ctx, customerPhone, followUpMessage(status)); err != nil {
		return fmt.Errorf("send follow-up message: %w", err)
	}

	return nil
}

func followUpMessage(status domain.OrderStatus) string {
	switch status {
	case domain.StatusConfirmed:
		return "Thank you! Your order has been confirmed and is being processed for delivery."
	case domain.StatusCancelled:
		return "Your order cancellation request has been received. The order will not be shipped."
	default:
		return ""
	}
}
