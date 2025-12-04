package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL        string
	Environment        string
	CheckIntervalsSecs int
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env not found")
	}

	return &Config{
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		Environment:        os.Getenv("Env"),
		CheckIntervalsSecs: getEnvAsInt("CHECK_INTERVAL_SECONDS", 60),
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
