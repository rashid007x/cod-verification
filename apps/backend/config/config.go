// Package config centralizes environment-based configuration loading. It
// has zero dependencies on the rest of the application so any layer may
// import it.
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the service.
type Config struct {
	Port string

	// LogLevel is one of "debug", "info", "warn", "error" (default "info").
	LogLevel string
	// LogFormat is "json" (default, for log aggregation) or "text" (more
	// readable for local development).
	LogFormat string

	ShopifyWebhookSecret    string
	ShopifyStoreDomain      string
	ShopifyAdminAccessToken string

	MetaAccessToken   string
	MetaPhoneNumberID string
	MetaVerifyToken   string
}

// Load reads configuration from the environment, falling back to a local
// .env file in development.
func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		log.Println("ℹ️ no .env file found, falling back to system environment variables")
	}

	cfg := &Config{
		Port:                    getEnv("PORT", "8080"),
		LogLevel:                getEnv("LOG_LEVEL", "info"),
		LogFormat:               getEnv("LOG_FORMAT", "json"),
		ShopifyWebhookSecret:    getEnv("SHOPIFY_WEBHOOK_SECRET", ""),
		ShopifyStoreDomain:      getEnv("SHOPIFY_STORE_DOMAIN", ""),
		ShopifyAdminAccessToken: getEnv("SHOPIFY_ADMIN_ACCESS_TOKEN", ""),
		MetaAccessToken:         getEnv("META_ACCESS_TOKEN", ""),
		MetaPhoneNumberID:       getEnv("META_PHONE_NUMBER_ID", ""),
		MetaVerifyToken:         getEnv("META_VERIFY_TOKEN", ""),
	}

	return cfg, cfg.validate()
}

func (c *Config) validate() error {
	missing := []string{}
	for name, val := range map[string]string{
		"SHOPIFY_WEBHOOK_SECRET":     c.ShopifyWebhookSecret,
		"SHOPIFY_STORE_DOMAIN":       c.ShopifyStoreDomain,
		"SHOPIFY_ADMIN_ACCESS_TOKEN": c.ShopifyAdminAccessToken,
		"META_ACCESS_TOKEN":          c.MetaAccessToken,
		"META_PHONE_NUMBER_ID":       c.MetaPhoneNumberID,
		"META_VERIFY_TOKEN":          c.MetaVerifyToken,
	} {
		if val == "" {
			missing = append(missing, name)
		}
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required environment variables: %v", missing)
	}

	return nil
}

func getEnv(key, fallback string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return fallback
}
