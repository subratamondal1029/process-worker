package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type App struct {
	PORT string
}

type Database struct {
	URL string
}

type Storage struct {
	ENDPOINT    string
	REGION      string
	BUCKET      string
	ACCESS_KEY  string
	SECRET_KEY  string
	USE_PATH    bool
	BUFFER_SIZE int64
	CONCURRENCY int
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
			ENDPOINT:    getEnv("STORAGE_ENDPOINT", ""),
			REGION:      getEnv("STORAGE_REGION", "auto"),
			BUCKET:      getEnv("STORAGE_BUCKET", ""),
			ACCESS_KEY:  getEnv("STORAGE_ACCESS_KEY", ""),
			SECRET_KEY:  getEnv("STORAGE_SECRET_KEY", ""),
			USE_PATH:    true,
			BUFFER_SIZE: getEnvAsInt64("STORAGE_BUFFER_SIZE", 8*1024*1024, true),
			CONCURRENCY: 1,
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

func getEnvAsInt64(key string, fallback int64, required bool) int64 {
	value := os.Getenv(key)

	if value == "" {
		if required {
			panic(key + " is not set")
		}
		return fallback
	}

	valueAsInt64, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		panic(key + " is not a valid integer")
	}

	return valueAsInt64
}

func Load() *Config {
	return configInstance
}
