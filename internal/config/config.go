package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT          string
	POSTGRES_CONN string
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		return nil, err
	}

	return &Config{
		PORT: os.Getenv("PORT"),
		POSTGRES_CONN: os.Getenv("POSTGRES_CONN"),
	}, nil
}
