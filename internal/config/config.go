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

type Job struct {
	MAX_FRESH     int64
	MAX_RETRY     int64
	MAX_ABANDONED int64
}

type Config struct {
	App      *App
	Database *Database
	Storage  *Storage
	Job      *Job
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
		Job: &Job{
			MAX_FRESH:     getEnvAsInt64("JOB_MAX_FRESH", 10, true),
			MAX_RETRY:     getEnvAsInt64("JOB_MAX_RETRY", 5, true),
			MAX_ABANDONED: getEnvAsInt64("JOB_MAX_ABANDONED", 3, true),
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
