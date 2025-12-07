package config

import (
	"log"
	"os"
)

type Config struct {
	AppPort     string
	MetricsPort string
	RabbitDSN   string
}

func Load() *Config {
	cfg := &Config{
		AppPort:     getEnv("APP_PORT", "8081"),
		MetricsPort: getEnv("METRICS_PORT", "8082"),
		RabbitDSN:   getEnv("RABBITMQ_DSN", ""),
	}

	if cfg.RabbitDSN == "" {
		log.Fatal("RABBITMQ_DSN is not set")
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}
