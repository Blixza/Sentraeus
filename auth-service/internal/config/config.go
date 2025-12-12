// Package config provides configuration loading and management for the authentication service.
package config

import (
	"fmt"
	"os"

	"github.com/ilyakaznacheev/cleanenv"
)

// AuthServiceConfig holds the configuration for the authentication service.
// Env specifies the application environment (e.g., development, production).
// Postgres holds the PostgreSQL database configuration.
// Redis holds the Redis database configuration.
// PrivateJWTKey is the private key used for signing JWT tokens.
// HTTP holds the HTTP server configuration.
type AuthServiceConfig struct {
	Env           string `env:"ENV" env-required:"true"`
	Postgres      DatabaseConfig
	Redis         RedisConfig
	PrivateJWTKey string `env:"PRIVATE_JWT_KEY" env-required:"true"`
	HTTP          HTTPConfig
}

// DatabaseConfig holds the PostgreSQL database configuration.
// Host specifies the database host.
// Port specifies the database port.
// User specifies the database user.
// Password specifies the database password.
// DBName specifies the name of the database.
// PostgresSchema specifies the schema for the PostgreSQL database.
type DatabaseConfig struct {
	Host           string `env:"POSTGRES_HOST"     env-required:"true"`
	Port           string `env:"POSTGRES_PORT"     env-required:"true"`
	User           string `env:"POSTGRES_USER"     env-required:"true"`
	Password       string `env:"POSTGRES_PASSWORD" env-required:"true"`
	DBName         string `env:"POSTGRES_DB"       env-required:"true"`
	PostgresSchema string `env:"POSTGRES_SCHEMA"   env-required:"true"`
}

// RedisConfig holds the Redis database configuration.
// Host specifies the Redis server host.
// Port specifies the Redis server port.
type RedisConfig struct {
	Host string `env:"REDIS_HOST" env-required:"true"`
	Port string `env:"REDIS_PORT" env-required:"true"`
}

// HTTPConfig holds the HTTP server configuration.
// Port specifies the port on which the HTTP server will listen.
type HTTPConfig struct {
	Port string `env:"HTTP_PORT" env-required:"true"`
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
