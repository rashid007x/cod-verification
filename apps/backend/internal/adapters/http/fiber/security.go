package fiber

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
)

// verifyShopifyHMAC checks the X-Shopify-Hmac-Sha256 header against the
// HMAC-SHA256 of the raw request body, keyed by the webhook secret.
func verifyShopifyHMAC(rawBody []byte, hmacHeader string, secret string) bool {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(rawBody)
	expectedMAC := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expectedMAC), []byte(hmacHeader))
}
