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
//
// A customer's first response to the WhatsApp prompt is treated as final:
// WhatsApp does not disable the other reply button after one is clicked, so
// without this check a later click could attach a conflicting tag (e.g.
// "COD-Cancelled" onto an order already tagged "COD-Confirmed"). Once an
// order is no longer pending, further clicks are acknowledged but ignored.
func (uc *OrderUseCase) HandleCustomerAction(ctx context.Context, actionID string, customerPhone string) error {
	action, orderID, err := domain.ParseCustomerAction(actionID)
	if err != nil {
		return err
	}

	currentStatus, err := uc.ecomPlatform.GetOrderStatus(ctx, orderID)
	if err != nil {
		return fmt.Errorf("get order %d status: %w", orderID, err)
	}

	if currentStatus != domain.StatusPending {
		if err := uc.messaging.SendTextMessage(ctx, customerPhone, alreadyProcessedMessage(currentStatus)); err != nil {
			return fmt.Errorf("send already-processed notice: %w", err)
		}
		return nil
	}

	newStatus := action.ResultingStatus()
	if err := uc.ecomPlatform.AddOrderTag(ctx, orderID, newStatus.ShopifyTag()); err != nil {
		return fmt.Errorf("tag order %d as %s: %w", orderID, newStatus.ShopifyTag(), err)
	}

	if err := uc.messaging.SendTextMessage(ctx, customerPhone, followUpMessage(newStatus)); err != nil {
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

func alreadyProcessedMessage(status domain.OrderStatus) string {
	switch status {
	case domain.StatusConfirmed:
		return "This order has already been confirmed and is being processed for delivery. It can no longer be cancelled here."
	case domain.StatusCancelled:
		return "This order has already been cancelled and will not be shipped. It can no longer be confirmed here."
	default:
		return ""
	}
}
