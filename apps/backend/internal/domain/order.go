package domain

// OrderStatus represents the lifecycle state of a COD order as it moves
// through customer verification.
type OrderStatus string

const (
	StatusPending   OrderStatus = "pending"
	StatusConfirmed OrderStatus = "confirmed"
	StatusCancelled OrderStatus = "cancelled"
)

// ShopifyTag returns the Shopify order tag associated with a status.
func (s OrderStatus) ShopifyTag() string {
	switch s {
	case StatusConfirmed:
		return "COD-Confirmed"
	case StatusCancelled:
		return "COD-Cancelled"
	default:
		return ""
	}
}

// StatusFromShopifyTags derives an order's verification status from its
// current Shopify tags. It is the inverse of ShopifyTag, used to detect
// whether an order has already been confirmed or cancelled before applying
// a new customer decision.
func StatusFromShopifyTags(tags []string) OrderStatus {
	for _, tag := range tags {
		switch tag {
		case StatusConfirmed.ShopifyTag():
			return StatusConfirmed
		case StatusCancelled.ShopifyTag():
			return StatusCancelled
		}
	}
	return StatusPending
}

// Customer is the recipient of order verification messages.
type Customer struct {
	Phone string
}

// Money is a minimal value object for order totals. Amount is kept as a
// string to preserve the exact decimal representation supplied by the
// upstream commerce platform.
type Money struct {
	Amount   string
	Currency string
}

// Order is the core aggregate the COD verification workflow operates on.
type Order struct {
	ID       int64
	Name     string
	Total    Money
	Customer Customer
	Status   OrderStatus
}

// CustomerAction is a decision a customer makes on an outbound WhatsApp
// confirmation prompt.
type CustomerAction string

const (
	ActionConfirm CustomerAction = "confirm"
	ActionCancel  CustomerAction = "cancel"
)

// ResultingStatus maps a customer action to the order status it produces.
func (a CustomerAction) ResultingStatus() OrderStatus {
	switch a {
	case ActionConfirm:
		return StatusConfirmed
	case ActionCancel:
		return StatusCancelled
	default:
		return StatusPending
	}
}
