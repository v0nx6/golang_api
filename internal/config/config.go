package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURl, Port, JWT string
}

func Load() (*Config, error) {
	err := godotenv.Load()

	if err != nil {
		log.Printf("something happen %v", err)
	}

	config := &Config{
		DatabaseURl: os.Getenv("DATABASE_URL"),
		Port:        os.Getenv("PORT"),
		JWT:         os.Getenv("JWT_SECRET"),
	}

	return config, nil
}
