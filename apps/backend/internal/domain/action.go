package domain

import (
	"strconv"
	"strings"
)

const (
	confirmActionPrefix = "confirm_"
	cancelActionPrefix  = "cancel_"
)

// ParseCustomerAction decodes a WhatsApp interactive button reply ID
// (e.g. "confirm_1234") into the customer action it represents and the
// order it applies to.
func ParseCustomerAction(actionID string) (CustomerAction, int64, error) {
	var (
		action     CustomerAction
		orderIDStr string
	)

	switch {
	case strings.HasPrefix(actionID, confirmActionPrefix):
		action = ActionConfirm
		orderIDStr = strings.TrimPrefix(actionID, confirmActionPrefix)
	case strings.HasPrefix(actionID, cancelActionPrefix):
		action = ActionCancel
		orderIDStr = strings.TrimPrefix(actionID, cancelActionPrefix)
	default:
		return "", 0, ErrInvalidAction
	}

	orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
	if err != nil {
		return "", 0, ErrInvalidAction
	}

	return action, orderID, nil
}
