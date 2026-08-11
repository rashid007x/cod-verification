package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"cod-whatsapp-engine/config"
)

type ShopifyService struct {
	cfg *config.Config
}

func NewShopifyService(cfg *config.Config) *ShopifyService {
	return &ShopifyService{cfg: cfg}
}

type GraphQLResponse struct {
	Data struct {
		TagsAdd struct {
			UserErrors []struct {
				Field   []string `json:"field"`
				Message string   `json:"message"`
			} `json:"userErrors"`
		} `json:"tagsAdd"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// AddOrderTag appends a tag (e.g. "COD-Confirmed") to a Shopify order using GraphQL
func (s *ShopifyService) AddOrderTag(orderID int64, newTag string) error {
	url := fmt.Sprintf("https://%s/admin/api/2024-04/graphql.json", s.cfg.ShopifyStoreDomain)

	// Format numeric ID into Shopify GraphQL GID format
	gid := fmt.Sprintf("gid://shopify/Order/%d", orderID)

	query := `
	mutation addTags($id: ID!, $tags: [String!]!) {
		tagsAdd(id: $id, tags: $tags) {
			node {
				id
			}
			userErrors {
				field
				message
			}
		}
	}`

	variables := map[string]interface{}{
		"id":   gid,
		"tags": []string{newTag},
	}

	payload := map[string]interface{}{
		"query":     query,
		"variables": variables,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}

	req.Header.Set("X-Shopify-Access-Token", s.cfg.ShopifyAdminAccessToken)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	bodyBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode >= 400 {
		return fmt.Errorf("Shopify API error, status code: %d, response: %s", resp.StatusCode, string(bodyBytes))
	}

	var gqlResp GraphQLResponse
	if err := json.Unmarshal(bodyBytes, &gqlResp); err != nil {
		return err
	}

	if len(gqlResp.Errors) > 0 {
		return fmt.Errorf("GraphQL error: %s", gqlResp.Errors[0].Message)
	}

	if len(gqlResp.Data.TagsAdd.UserErrors) > 0 {
		return fmt.Errorf("Shopify tag error: %s", gqlResp.Data.TagsAdd.UserErrors[0].Message)
	}

	return nil
}
