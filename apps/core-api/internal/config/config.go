package config

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
)

// Config holds runtime configuration loaded from environment variables.
type Config struct {
	Port             string
	DatabaseURL      string
	RedisURL         string
	AIAPIURL         string
	WebhookSecret    string
	PIIEncryptionKey []byte // Always 32 bytes for AES-256-GCM
	JWTSecret        string
}

// Load reads configuration from environment variables with safe development defaults.
func Load() Config {
	port := getEnv("PORT", "8080")
	dbURL := os.Getenv("DATABASE_URL")
	redisURL := os.Getenv("REDIS_URL")
	aiAPIURL := getEnv("AI_API_URL", "http://localhost:8000")
	webhookSecret := getEnv("WEBHOOK_SECRET", "dev-registry-webhook-secret")
	rawPIIKey := getEnv("PII_ENCRYPTION_KEY", "dev-proptech-pii-encryption-key-32b")
	jwtSecret := getEnv("JWT_SECRET", "dev-proptech-jwt-secret")

	return Config{
		Port:             port,
		DatabaseURL:      dbURL,
		RedisURL:         redisURL,
		AIAPIURL:         aiAPIURL,
		WebhookSecret:    webhookSecret,
		PIIEncryptionKey: derive32ByteKey(rawPIIKey),
		JWTSecret:        jwtSecret,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// derive32ByteKey normalizes any hex or passphrase key into a 32-byte AES-256 key.
func derive32ByteKey(raw string) []byte {
	if len(raw) == 64 {
		if decoded, err := hex.DecodeString(raw); err == nil && len(decoded) == 32 {
			return decoded
		}
	}
	if len(raw) == 32 {
		return []byte(raw)
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:]
}
