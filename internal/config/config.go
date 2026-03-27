package config

import (
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	CookieSecret   string
	GoogleClientID string
	GoogleSecret   string
	GoogleRedirect string
	SMTPHost       string
	SMTPPort       string
	SMTPUser       string
	SMTPPass       string
	AppURL         string
	AIAPIKey       string
	AIBaseURL      string
	MpesaKey       string
	MpesaSecret    string
	MpesaShortCode string
	MpesaEnv       string
	Env            string
	TokenTTL       time.Duration
	CookieTTL      time.Duration
}

func Load() *Config {

	_ = godotenv.Load()
	
	return &Config{
		Port:           getEnv("PORT", "8080"),
		DatabaseURL:    mustEnv("DATABASE_URL"),
		JWTSecret:      mustEnv("JWT_SECRET"),
		CookieSecret:   mustEnv("COOKIE_SECRET"),
		GoogleClientID: mustEnv("GOOGLE_CLIENT_ID"),
		GoogleSecret:   mustEnv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirect: getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback"),
		SMTPHost:       getEnv("SMTP_HOST", "smtp.gmail.com"),
		SMTPPort:       getEnv("SMTP_PORT", "587"),
		SMTPUser:       getEnv("SMTP_USER", ""),
		SMTPPass:       getEnv("SMTP_PASS", ""),
		AppURL:         getEnv("APP_URL", "http://localhost:8080"),
		// AIAPIKey:       getEnv("AI_API_KEY", ""),
		// AIBaseURL:      getEnv("AI_BASE_URL", ""),
		// MpesaKey:       getEnv("MPESA_KEY", ""),
		// MpesaSecret:    getEnv("MPESA_SECRET", ""),
		// MpesaShortCode: getEnv("MPESA_SHORTCODE", "174379"),
		// MpesaEnv:       getEnv("MPESA_ENV", "sandbox"),
		Env:            getEnv("ENV", "development"),
		TokenTTL:       30 * 24 * time.Hour,
		CookieTTL:      30 * 24 * time.Hour,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic("required env variable not set: " + key)
	}
	return v
}
