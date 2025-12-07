// Package config provides the application configuration.
package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config represents the application configuration.
type Config struct {
	// DatabaseURL is connection string for PostgreSQL database.
	DatabaseURL        string

	// ??
	Environment        string

	// CheckIntervalsSecs is duration (in seconds) between service health checks.
	CheckIntervalsSecs int
}

const defaultCheckIntervalsSecs = 60

// Load loads the configuration from environment variables.
func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found")
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		Environment:        os.Getenv("Env"),
		CheckIntervalsSecs: getEnvAsInt("CHECK_INTERVAL_SECONDS", defaultCheckIntervalsSecs),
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
