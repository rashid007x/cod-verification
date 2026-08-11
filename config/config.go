package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port                    string
	ShopifyWebhookSecret    string
	ShopifyStoreDomain      string
	ShopifyAdminAccessToken string
	MetaAccessToken         string
	MetaPhoneNumberID       string
	MetaVerifyToken         string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("ℹ️ No .env file found or failed to load, falling back to system environment variables.")
	}

	cfg := &Config{
		Port:                    getEnv("PORT", "8080"),
		ShopifyWebhookSecret:    getEnv("SHOPIFY_WEBHOOK_SECRET", ""),
		ShopifyStoreDomain:      getEnv("SHOPIFY_STORE_DOMAIN", ""),
		ShopifyAdminAccessToken: getEnv("SHOPIFY_ADMIN_ACCESS_TOKEN", ""),
		MetaAccessToken:         getEnv("META_ACCESS_TOKEN", ""),
		MetaPhoneNumberID:       getEnv("META_PHONE_NUMBER_ID", ""),
		MetaVerifyToken:         getEnv("META_VERIFY_TOKEN", ""),
	}

	if cfg.ShopifyWebhookSecret == "" || cfg.ShopifyAdminAccessToken == "" || cfg.MetaAccessToken == "" {
		log.Println("⚠️ Warning: One or more critical environment variables are missing!")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return fallback
}
