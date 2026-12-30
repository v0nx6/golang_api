package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURl, Port string
}

func Load() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		log.Printf("something happen %v", err)
	}

	config := &Config{
		DatabaseURl: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
	}

	return config, nil
}
