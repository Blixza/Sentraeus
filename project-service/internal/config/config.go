// Package config provides configuration loading and management for the authentication service.
package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// ProjectServiceConfig holds the configuration for the project service.
type ProjectServiceConfig struct {
	Env          string `env:"ENV" env-required:"true"`
	Postgres     DatabaseConfig
	PublicJWTKey string `env:"PUBLIC_JWT_KEY" env-required:"true"`
	HTTP         HTTPConfig
	GRPC         GRPCConfig
	Monitoring   MonitoringServiceGRPC
}

// GRPCConfig holds the gRPC server configuration.
type GRPCConfig struct {
	Port string `env:"GRPC_PORT" env-required:"true"`
}

// DatabaseConfig holds the PostgreSQL database configuration.
type DatabaseConfig struct {
	Host           string `env:"POSTGRES_HOST"     env-required:"true"`
	Port           string `env:"POSTGRES_PORT"     env-required:"true"`
	User           string `env:"POSTGRES_USER"     env-required:"true"`
	Password       string `env:"POSTGRES_PASSWORD" env-required:"true"`
	DBName         string `env:"POSTGRES_DB"       env-required:"true"`
	PostgresSchema string `env:"POSTGRES_SCHEMA"   env-required:"true"`
}

// HTTPConfig holds the HTTP server configuration.
// Port specifies the port on which the HTTP server will listen.
type HTTPConfig struct {
	Port string `env:"HTTP_PORT" env-required:"true"`
}

// MonitoringServiceGRPC holds the gRPC server configuration.
type MonitoringServiceGRPC struct {
	Addr string `env:"MONITORING_SERVICE_GRPC_ADDR" env-required:"true"`
}

// LoadConfig loads the configuration from the specified file path or environment variables.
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
