package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port         string
	NakamaHost   string
	NakamaPort   string
	NakamaKey    string
	NakamaSecret string
}

func Load() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Printf("warning: could not load .env file: %v", err)
	}

	cfg := &Config{
		Port:         getEnv("PORT", "8080"),
		NakamaHost:   getEnv("NAKAMA_HOST", "127.0.0.1"),
		NakamaPort:   getEnv("NAKAMA_PORT", "7350"),
		NakamaKey:    getEnv("NAKAMA_KEY", "defaultkey"),
		NakamaSecret: getEnv("NAKAMA_SECRET", "defaultsecret"),
	}

	return cfg
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
