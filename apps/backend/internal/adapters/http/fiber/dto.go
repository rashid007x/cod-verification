package fiber

import "backend/internal/domain"

// shopifyOrderWebhookDTO is the wire shape of a Shopify "order/create"
// webhook payload. JSON tags belong here, at the adapter boundary, and not
// on domain types.
type shopifyOrderWebhookDTO struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	TotalPrice string `json:"total_price"`
	Currency   string `json:"currency"`
	Phone      string `json:"phone"`
	Customer   struct {
		Phone string `json:"phone"`
	} `json:"customer"`
	ShippingAddress struct {
		Phone string `json:"phone"`
	} `json:"shipping_address"`
	BillingAddress struct {
		Phone string `json:"phone"`
	} `json:"billing_address"`
}

// toDomain maps the wire payload to the domain.Order aggregate, resolving
// the first usable phone number across the order/customer/shipping/billing
// fields and normalizing it to MSISDN format.
func (dto shopifyOrderWebhookDTO) toDomain() domain.Order {
	rawPhone := dto.Phone
	if rawPhone == "" {
		rawPhone = dto.Customer.Phone
	}
	if rawPhone == "" {
		rawPhone = dto.ShippingAddress.Phone
	}
	if rawPhone == "" {
		rawPhone = dto.BillingAddress.Phone
	}

	return domain.Order{
		ID:   dto.ID,
		Name: dto.Name,
		Total: domain.Money{
			Amount:   dto.TotalPrice,
			Currency: dto.Currency,
		},
		Customer: domain.Customer{
			Phone: domain.NormalizePhone(rawPhone),
		},
		Status: domain.StatusPending,
	}
}

// whatsAppEventDTO is the wire shape of a Meta WhatsApp Cloud API webhook
// event. Besides interactive button replies, Meta also posts to the same
// webhook for message delivery status callbacks (sent/delivered/read),
// which arrive under "statuses" rather than "messages".
type whatsAppEventDTO struct {
	Entry []whatsAppEntry `json:"entry"`
}

type whatsAppEntry struct {
	Changes []whatsAppChange `json:"changes"`
}

type whatsAppChange struct {
	Value whatsAppValue `json:"value"`
}

type whatsAppValue struct {
	Messages []whatsAppMessage `json:"messages"`
	Statuses []whatsAppStatus  `json:"statuses"`
}

type whatsAppMessage struct {
	ID          string              `json:"id"`
	From        string              `json:"from"`
	Type        string              `json:"type"`
	Interactive whatsAppInteractive `json:"interactive"`
}

type whatsAppInteractive struct {
	ButtonReply whatsAppButtonReply `json:"button_reply"`
}

type whatsAppButtonReply struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type whatsAppStatus struct {
	Status string `json:"status"`
}

// interactiveButtonReply extracts the sender phone, button reply ID, and
// WhatsApp message ID (for idempotency deduplication) from the first
// interactive message in the event, if present.
func (dto whatsAppEventDTO) interactiveButtonReply() (actionID, from, messageID string, ok bool) {
	if len(dto.Entry) == 0 || len(dto.Entry[0].Changes) == 0 {
		return "", "", "", false
	}

	messages := dto.Entry[0].Changes[0].Value.Messages
	if len(messages) == 0 {
		return "", "", "", false
	}

	msg := messages[0]
	if msg.Type != "interactive" {
		return "", "", "", false
	}

	return msg.Interactive.ButtonReply.ID, msg.From, msg.ID, true
}

// ignoredReason describes why an event was not an interactive button
// reply, for debug logging. Meta fires this webhook for delivery status
// callbacks (sent/delivered/read) far more often than for actual replies.
func (dto whatsAppEventDTO) ignoredReason() string {
	if len(dto.Entry) == 0 || len(dto.Entry[0].Changes) == 0 {
		return "empty payload"
	}

	value := dto.Entry[0].Changes[0].Value
	if len(value.Statuses) > 0 {
		return "message status callback: " + value.Statuses[0].Status
	}
	if len(value.Messages) > 0 && value.Messages[0].Type != "interactive" {
		return "non-interactive message: " + value.Messages[0].Type
	}
	return "no messages or statuses in payload"
}
