// Package config provides the configuration for the application.
package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// Config holds the application configuration.
type Config struct {
	Environment   string `env:"ENV"            env-default:"dev"`
	TelegramToken string `env:"TELEGRAM_TOKEN"`
	DatabaseURL   string `env:"DATABASE_URL"`
	KafkaConfig   KafkaConfig
	RedisConfig   RedisConfig
}

// KafkaConfig holds the Kafka configuration.
type KafkaConfig struct {
	Brokers []string `env:"KAFKA_BROKERS"`
	Topic   string   `env:"KAFKA_TOPIC"`
}

// RedisConfig holds the Redis configuration.
type RedisConfig struct {
	RedisURL     string `env:"REDIS_URL"     env-required:"true"`
	RedisTimeout int    `env:"REDIS_TIMEOUT" env-default:"5"`
}

// New returns a new Config.
func New() (*Config, error) {
	cfgPath := os.Getenv("CONFIG_PATH")
	//nolint:exhaustruct
	cfg := &Config{}

	if cfgPath != "" {
		err := cleanenv.ReadConfig(cfgPath, cfg)
		if err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}

		return cfg, nil
	}

	err := cleanenv.ReadEnv(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to parse env config: %w", err)
	}

	return cfg, nil
}
