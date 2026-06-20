package config

import (
	"log"
	"os"
)

type Config struct {
	SecretToken string
}

func NewConfigMust() (config *Config) {
	secretToken := os.Getenv("SECRET_TOKEN")
	if secretToken == "" {
		log.Fatalf("SECRET_TOKEN is not set in environment")
	}

	return &Config{
		SecretToken: secretToken,
	}
}
