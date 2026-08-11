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

	"backend/internal/domain"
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

// graphQLError is Shopify's shape for a top-level GraphQL error (as
// opposed to a mutation's userErrors, which indicate a rejected input
// rather than a malformed request).
type graphQLError struct {
	Message string `json:"message"`
}

type graphQLErrors []graphQLError

// userErrorMessage is a mutation-level userError, e.g. tagsAdd rejecting
// an input.
type userErrorMessage struct {
	Field   []string `json:"field"`
	Message string   `json:"message"`
}

type tagsAddResponse struct {
	Data struct {
		TagsAdd struct {
			UserErrors []userErrorMessage `json:"userErrors"`
		} `json:"tagsAdd"`
	} `json:"data"`
	Errors graphQLErrors `json:"errors"`
}

const orderTagsQuery = `
query getOrderTags($id: ID!) {
	order(id: $id) {
		tags
	}
}`

type orderTagsResponse struct {
	Data struct {
		Order *struct {
			Tags []string `json:"tags"`
		} `json:"order"`
	} `json:"data"`
	Errors graphQLErrors `json:"errors"`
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

func orderGID(orderID int64) string {
	return fmt.Sprintf("gid://shopify/Order/%d", orderID)
}

// AddOrderTag appends a tag (e.g. "COD-Confirmed") to a Shopify order via
// the tagsAdd GraphQL mutation.
func (c *Client) AddOrderTag(ctx context.Context, orderID int64, tag string) error {
	url := fmt.Sprintf("https://%s/admin/api/%s/graphql.json", c.storeDomain, apiVersion)
	gid := orderGID(orderID)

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

// GetOrderStatus derives an order's COD verification status from its
// current Shopify tags, so callers can detect whether it has already been
// confirmed or cancelled before applying a new decision.
func (c *Client) GetOrderStatus(ctx context.Context, orderID int64) (domain.OrderStatus, error) {
	url := fmt.Sprintf("https://%s/admin/api/%s/graphql.json", c.storeDomain, apiVersion)

	payload := map[string]interface{}{
		"query": orderTagsQuery,
		"variables": map[string]interface{}{
			"id": orderGID(orderID),
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal graphql payload: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build shopify request: %w", err)
	}
	req.Header.Set("X-Shopify-Access-Token", c.accessToken)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("call shopify api: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read shopify response: %w", err)
	}

	if resp.StatusCode >= http.StatusBadRequest {
		return "", fmt.Errorf("shopify api error: status %d, body %s", resp.StatusCode, respBody)
	}

	var gqlResp orderTagsResponse
	if err := json.Unmarshal(respBody, &gqlResp); err != nil {
		return "", fmt.Errorf("decode shopify response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return "", fmt.Errorf("shopify graphql error: %s", gqlResp.Errors[0].Message)
	}

	if gqlResp.Data.Order == nil {
		return "", domain.ErrOrderNotFound
	}

	return domain.StatusFromShopifyTags(gqlResp.Data.Order.Tags), nil
}
