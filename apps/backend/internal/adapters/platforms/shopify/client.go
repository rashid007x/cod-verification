// Package shopify implements ports.EcomPlatformPort against the Shopify
// Admin GraphQL API.
package shopify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"backend/internal/ports"
)

const apiVersion = "2024-04"

const tagsAddMutation = `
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

type tagsAddResponse struct {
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

// Client is a Shopify Admin GraphQL API client.
type Client struct {
	storeDomain string
	accessToken string
	httpClient  *http.Client
}

// NewClient constructs a Shopify Admin API client.
func NewClient(storeDomain, accessToken string) *Client {
	return &Client{
		storeDomain: storeDomain,
		accessToken: accessToken,
		httpClient:  &http.Client{Timeout: 15 * time.Second},
	}
}

var _ ports.EcomPlatformPort = (*Client)(nil)

// AddOrderTag appends a tag (e.g. "COD-Confirmed") to a Shopify order via
// the tagsAdd GraphQL mutation.
func (c *Client) AddOrderTag(ctx context.Context, orderID int64, tag string) error {
	url := fmt.Sprintf("https://%s/admin/api/%s/graphql.json", c.storeDomain, apiVersion)
	gid := fmt.Sprintf("gid://shopify/Order/%d", orderID)

	payload := map[string]interface{}{
		"query": tagsAddMutation,
		"variables": map[string]interface{}{
			"id":   gid,
			"tags": []string{tag},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal graphql payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("build shopify request: %w", err)
	}
	req.Header.Set("X-Shopify-Access-Token", c.accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("call shopify api: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("read shopify response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		return fmt.Errorf("shopify api error: status %d, body %s", resp.StatusCode, respBody)
	}

	var gqlResp tagsAddResponse
	if err := json.Unmarshal(respBody, &gqlResp); err != nil {
		return fmt.Errorf("decode shopify response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return fmt.Errorf("shopify graphql error: %s", gqlResp.Errors[0].Message)
	}

	if len(gqlResp.Data.TagsAdd.UserErrors) > 0 {
		return fmt.Errorf("shopify tag error: %s", gqlResp.Data.TagsAdd.UserErrors[0].Message)
	}

	return nil
}
