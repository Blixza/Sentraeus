// Package config provides config structures and functions for loading application
// configuration, primarily from environment variables
// @param env - Environment variable key name (e.g., "DATABASE_URL")
// @returns The loaded configuration struct
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config holds all application configuration parameters loaded from environment
// variables, with sensible defaults applied.
type Config struct {
	// DatabaseURL is connection string for PostgreSQL database.
	DatabaseURL        string

	// ??
	Environment        string

	// CheckIntervalsSecs is duration (in seconds) between service health checks.
	CheckIntervalsSecs int
}

const (
	// DefaultCheckIntervalSeconds is default duration (in seconds) between service health checks.
	DefaultCheckIntervalSeconds = 60
)

// Load attempts to load the .env file and reads configuration values from
// environment variables, applying default values where environment variables
// are not set.
func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found")
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		Environment:        os.Getenv("Env"),
		CheckIntervalsSecs: getEnvAsInt("CHECK_INTERVAL_SECONDS", DefaultCheckIntervalSeconds),
	}
}

func getEnvAsInt(name string, defaultVal int) int {
	valStr := os.Getenv(name)
	if valStr == "" {
		return defaultVal
	}

	var val int

	_, err := fmt.Sscan(valStr, &val)
	if err != nil {
		return defaultVal
	}

	return val
}
