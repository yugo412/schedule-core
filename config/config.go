package config

import (
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultRedirectBaseUrl  = "https://jadwallari.com"
	defaultMeilisearchIndex = "schedules"
	defaultTimezone         = "Asia/Jakarta"
	defaultPerPage          = 20
	defaultMaxPerPage       = 100
	defaultRateLimit        = 120
	defaultCorsOrigins      = "https://schedules.run,https://www.schedules.run"
)

type Config struct {
	AppEnv              string
	AppPort             string
	DbPath              string
	MainUrl             string
	RedirectBaseUrl     string
	UTMSource           string
	LinkCheckWebhookURL string

	UmamiUrl       string
	UmamiWebsiteId string
	UmamiUsername  string
	UmamiPassword  string

	MeilisearchHost      string
	MeilisearchSearchKey string
	MeilisearchIndex     string
	MeilisearchPrefix    string

	ApiTimezone    string
	ApiPerPage     int
	ApiMaxPerPage  int
	ApiCorsOrigins []string
	ApiRateLimit   int
}

func Load() (*Config, error) {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("failed to load .env file: %v", err)

		return nil, err
	}

	cfg := &Config{
		AppEnv:              os.Getenv("APP_ENV"),
		AppPort:             os.Getenv("APP_PORT"),
		DbPath:              os.Getenv("DB_PATH"),
		MainUrl:             os.Getenv("MAIN_URL"),
		RedirectBaseUrl:     envOrDefault("APP_REDIRECT_URL", defaultRedirectBaseUrl),
		UTMSource:           os.Getenv("UTM_SOURCE"),
		LinkCheckWebhookURL: os.Getenv("LINK_CHECK_WEBHOOK_URL"),

		UmamiUrl:       os.Getenv("UMAMI_URL"),
		UmamiWebsiteId: os.Getenv("UMAMI_WEBSITE_ID"),
		UmamiUsername:  os.Getenv("UMAMI_USERNAME"),
		UmamiPassword:  os.Getenv("UMAMI_PASSWORD"),

		MeilisearchHost:      os.Getenv("MEILISEARCH_HOST"),
		MeilisearchSearchKey: envOrDefault("MEILISEARCH_SEARCH_KEY", os.Getenv("MEILISEARCH_PUB_KEY")),
		MeilisearchIndex:     envOrDefault("MEILISEARCH_INDEX", defaultMeilisearchIndex),
		MeilisearchPrefix:    os.Getenv("MEILISEARCH_PREFIX"),

		ApiTimezone:    envOrDefault("API_TIMEZONE", defaultTimezone),
		ApiPerPage:     envInt("API_PER_PAGE", defaultPerPage),
		ApiMaxPerPage:  envInt("API_MAX_PER_PAGE", defaultMaxPerPage),
		ApiCorsOrigins: envCSV("API_CORS_ORIGINS", defaultCorsOrigins),
		ApiRateLimit:   envInt("API_RATE_LIMIT", defaultRateLimit),
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}

	return fallback
}

func envInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}

func envCSV(key, fallback string) []string {
	value := envOrDefault(key, fallback)
	parts := strings.Split(value, ",")
	values := make([]string, 0, len(parts))

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			values = append(values, part)
		}
	}

	return values
}
