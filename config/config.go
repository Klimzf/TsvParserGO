package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost       string
	DBPort       int
	DBUser       string
	DBPassword   string
	DBName       string
	WatchDir     string
	OutputDir    string
	ErrorLogPath string
	ServerPort   string
}

func LoadConfig() (Config, error) {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Warning: .env file not found, using environment variables")
	}

	return Config{
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getIntEnv("DB_PORT", 3306),
		DBUser:       getEnv("DB_USER", "root"),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBName:       getEnv("DB_NAME", "device_data"),
		WatchDir:     getEnv("WATCH_DIR", "./input"),
		OutputDir:    getEnv("OUTPUT_DIR", "./output"),
		ErrorLogPath: getEnv("ERROR_LOG_PATH", "./logs/errors.log"),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
	}, nil
}

func getEnv(key string, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value, exists := os.LookupEnv(key); exists {
		if parsedValue, err := strconv.Atoi(value); err == nil {
			return parsedValue
		}
	}
	return defaultValue
}
