package config

import "os"

type Config struct {
	RabbitDSN string
}

func Load() *Config {
	dsn := os.Getenv("RABBITMQ_DSN")

	return &Config{
		RabbitDSN: dsn,
	}
}
