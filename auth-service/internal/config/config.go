// Package config provides configuration loading and management for the authentication service.
package config

import (
	"fmt"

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
type DatabaseConfig struct {
	Host     string `env:"POSTGRES_HOST"     env-required:"true"`
	Port     string `env:"POSTGRES_PORT"     env-required:"true"`
	User     string `env:"POSTGRES_USER"     env-required:"true"`
	Password string `env:"POSTGRES_PASSWORD" env-required:"true"`
	DBName   string `env:"POSTGRES_DB"       env-required:"true"`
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
	var err error

	if path == "" {
		err = cleanenv.ReadEnv(cfg)
	} else {
		err = cleanenv.ReadConfig(path, cfg)
	}

	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	return nil
}
