package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

func Load() error {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("load .env: %w", err)
	}
	return nil
}

func GetString(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		panic("key not found")
	}
	return value
}

func GetStringOrDefault(key string, defaultValue string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return defaultValue
	}
	return value
}

func GetInt(key string) int {
	value := GetString(key)
	i, err := strconv.Atoi(value)
	if err != nil {
		panic(err)
	}
	return i
}

func GetJWTSecret() ([]byte, error) {
	secret, ok := os.LookupEnv("JWT_SECRET")
	if !ok || len([]byte(secret)) < 32 {
		return nil, fmt.Errorf("JWT_SECRET must be set to at least 32 bytes")
	}
	return []byte(secret), nil
}
