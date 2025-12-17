package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

type MonitoringServiceConfig struct {
	Environment        string `env:"ENV" env-required:"true"`
	CheckIntervalsSecs int    `env:"CHECK_INTERVAL_SECONDS" env-default:"60"`
	Postgres           DatabaseConfig
	HTTP               HTTPConfig
	JWTPublicKey       string `env:"JWT_PUBLIC_KEY" env-required:"true"`
	GRPC               GRPCConfig
	ProjectService     ProjectService
	Kafka              KafkaConfig
}

type DatabaseConfig struct {
	Host           string `env:"POSTGRES_HOST"     env-required:"true"`
	Port           string `env:"POSTGRES_PORT"     env-required:"true"`
	User           string `env:"POSTGRES_USER"     env-required:"true"`
	Password       string `env:"POSTGRES_PASSWORD" env-required:"true"`
	DBName         string `env:"POSTGRES_DB"       env-required:"true"`
	PostgresSchema string `env:"POSTGRES_SCHEMA" env-required:"true"`
}

type HTTPConfig struct {
	Port string `env:"HTTP_PORT" env-required:"true"`
}

type GRPCConfig struct {
	Port string `env:"GRPC_PORT" env-required:"true"`
}

type ProjectService struct {
	Addr string `env:"PROJECT_SERVICE_ADDR" env-required:"true"`
}

type KafkaConfig struct {
	Host string `env:"KAFKA_HOST" env-required:"true"`
	Port string `env:"KAFKA_PORT" env-required:"true"`
}

func LoadConfig(path string, cfg any) error {
	err := cleanenv.ReadConfig(path, cfg)
	if err != nil {
		if os.IsNotExist(err) {
			errEnv := cleanenv.ReadEnv(cfg)
			if errEnv != nil {
				return fmt.Errorf("failed to load config: no file found and env not set: %w", errEnv)
			}

			return nil
		}

		return fmt.Errorf("failed to read config file: %w", err)
	}

	return nil
}
