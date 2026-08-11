package domain

import "errors"

// Domain errors are sentinel values so adapters can map them to
// transport-specific responses (e.g. HTTP status codes) via errors.Is.
var (
	ErrOrderNotFound           = errors.New("order not found")
	ErrInvalidAction           = errors.New("invalid or unrecognized customer action")
	ErrMissingCustomerPhone    = errors.New("order has no usable customer phone number")
	ErrInvalidWebhookSignature = errors.New("invalid webhook signature")
	ErrInvalidPayload          = errors.New("invalid or malformed payload")
)
