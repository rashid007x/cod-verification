package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"cod-whatsapp-engine/config"
)

type WhatsAppService struct {
	cfg *config.Config
}

func NewWhatsAppService(cfg *config.Config) *WhatsAppService {
	return &WhatsAppService{cfg: cfg}
}

type OrderPayload struct {
	ID         int64
	Name       string
	TotalPrice string
	Currency   string
	Phone      string
}

func (w *WhatsAppService) SendInteractiveConfirmation(order OrderPayload) error {
	url := fmt.Sprintf("https://graph.facebook.com/v22.0/%s/messages", w.cfg.MetaPhoneNumberID)

	bodyText := fmt.Sprintf(
		"Hello! 👋\n\nThank you for your order *%s*!\n\n💰 *Total:* %s %s\n📦 *Payment Method:* Cash on Delivery\n\nPlease confirm your order by clicking a button below:",
		order.Name, order.TotalPrice, order.Currency,
	)

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                order.Phone,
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

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+w.cfg.MetaAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("Meta API error, status code: %d", resp.StatusCode)
	}

	return nil
}

// SendTextMessage sends a basic text message to a WhatsApp recipient
func (w *WhatsAppService) SendTextMessage(to string, text string) error {
	url := fmt.Sprintf("https://graph.facebook.com/v22.0/%s/messages", w.cfg.MetaPhoneNumberID)

	payload := map[string]interface{}{
		"messaging_product": "whatsapp",
		"to":                to,
		"type":              "text",
		"text": map[string]string{
			"body": text,
		},
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", w.cfg.MetaAccessToken))
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("WhatsApp API error, status code: %d", resp.StatusCode)
	}

	return nil
}
