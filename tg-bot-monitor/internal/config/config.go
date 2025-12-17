package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Environment   string `env:"ENV" env-default:"dev"`
	TelegramToken string `env:"TELEGRAM_TOKEN"`
	DatabaseURL   string `env:"DATABASE_URL"`
	KafkaConfig   KafkaConfig
	RedisConfig   RedisConfig
}

type KafkaConfig struct {
	Brokers []string `env:"KAFKA_BROKERS"`
	Topic   string   `env:"KAFKA_TOPIC"`
}

type RedisConfig struct {
	RedisURL     string `env:"REDIS_URL,required"`
	RedisTimeout int    `env:"REDIS_TIMEOUT" envDefault:"5"`
}

func New() (*Config, error) {
	cfgPath := os.Getenv("CONFIG_PATH")
	cfg := &Config{}

	if cfgPath != "" {
		if err := cleanenv.ReadConfig(cfgPath, cfg); err != nil {
			return nil, fmt.Errorf("failed to parse config file: %w", err)
		}
		return cfg, nil
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		return nil, fmt.Errorf("failed to parse env config: %w", err)
	}

	return cfg, nil
}
