package config

import (
	"os"
)

type Config struct {
	RedisURL     string
	QdrantURL    string
	OpenAIAPIKey string
	Port         string
}

func Load() *Config {
	return &Config{
		RedisURL:     getEnv("REDIS_URL", "redis://localhost:6379"),
		QdrantURL:    getEnv("QDRANT_URL", "http://localhost:6333"),
		OpenAIAPIKey: getEnv("OPENAI_API_KEY", ""),
		Port:         getEnv("PORT", "8080"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
