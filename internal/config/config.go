package config

import (
	"os"

	"github.com/joho/godotenv"
)

type App struct {
	PORT string
}

type Database struct {
	URL string
}

type Storage struct {
	ENDPOINT   string
	REGION     string
	BUCKET     string
	ACCESS_KEY string
	SECRET_KEY string
	USE_PATH   bool
}

type Config struct {
	App      *App
	Database *Database
	Storage  *Storage
}

var configInstance *Config

func init() {
	godotenv.Load()

	configInstance = &Config{
		App: &App{
			PORT: getEnv("PORT", "8080"),
		},
		Database: &Database{

			URL: getEnv("DATABASE_URL", ""),
		},
		Storage: &Storage{
			ENDPOINT:   getEnv("STORAGE_ENDPOINT", ""),
			REGION:     getEnv("STORAGE_REGION", "auto"),
			BUCKET:     getEnv("STORAGE_BUCKET", ""),
			ACCESS_KEY: getEnv("STORAGE_ACCESS_KEY", ""),
			SECRET_KEY: getEnv("STORAGE_SECRET_KEY", ""),
			USE_PATH:   true,
		},
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		if fallback == "" {
			panic(key + " is not set")
		}

		return fallback
	}

	return value
}

func Load() *Config {
	return configInstance
}
