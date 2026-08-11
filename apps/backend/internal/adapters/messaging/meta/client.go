// Package meta implements ports.MessagingServicePort against the Meta
// WhatsApp Cloud API.
package meta

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"backend/internal/domain"
	"backend/internal/ports"
)

const apiVersion = "v22.0"

// Client is a Meta WhatsApp Cloud API client.
type Client struct {
	accessToken   string
	phoneNumberID string
	httpClient    *http.Client
}

// NewClient constructs a Meta WhatsApp Cloud API client.
func NewClient(accessToken, phoneNumberID string) *Client {
	return &Client{
		accessToken:   accessToken,
		phoneNumberID: phoneNumberID,
		httpClient:    &http.Client{Timeout: 15 * time.Second},
	}
}

var _ ports.MessagingServicePort = (*Client)(nil)

// SendInteractiveConfirmation sends a COD order confirmation prompt with
// "Confirm"/"Cancel" reply buttons.
func (c *Client) SendInteractiveConfirmation(ctx context.Context, order domain.Order) error {
	bodyText := fmt.Sprintf(
		"Hello! 👋\n\nThank you for your order *%s*!\n\n💰 *Total:* %s %s\n📦 *Payment Method:* Cash on Delivery\n\nPlease confirm your order by clicking a button below:",
		order.Name, order.Total.Amount, order.Total.Currency,
	)

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                order.Customer.Phone,
		"type":              "interactive",
		"interactive": map[string]interface{}{
			"type": "button",
			"body": map[string]string{
				"text": bodyText,
			},
			"action": map[string]interface{}{
				"buttons": []map[string]interface{}{
					{
						"type": "reply",
						"reply": map[string]string{
							"id":    fmt.Sprintf("confirm_%d", order.ID),
							"title": "✅ Confirm Order",
						},
					},
					{
						"type": "reply",
						"reply": map[string]string{
							"id":    fmt.Sprintf("cancel_%d", order.ID),
							"title": "❌ Cancel Order",
						},
					},
				},
			},
		},
	}

	return c.sendMessage(ctx, payload)
}

// SendTextMessage sends a plain-text WhatsApp message.
func (c *Client) SendTextMessage(ctx context.Context, to string, text string) error {
	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                to,
		"type":              "text",
		"text": map[string]string{
			"body": text,
		},
	}

	return c.sendMessage(ctx, payload)
}

func (c *Client) sendMessage(ctx context.Context, payload map[string]interface{}) error {
	url := fmt.Sprintf("https://graph.facebook.com/%s/%s/messages", apiVersion, c.phoneNumberID)

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal message payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build meta request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call meta api: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("meta api error: status %d", resp.StatusCode)
	}

	return nil
}
