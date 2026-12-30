package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT         string
	DATABASE_URL string
}

var configInstance *Config

func init() {
	godotenv.Load()

	configInstance = &Config{
		PORT:         getEnv("PORT", true, "8080"),
		DATABASE_URL: getEnv("DATABASE_URL", true, ""),
	}
}

func getEnv(key string, required bool, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		if required {
			log.Panicf("required environment variable not set: %s", key)
		}
		return fallback
	}

	return value
}

func Load() *Config {
	return configInstance
}
