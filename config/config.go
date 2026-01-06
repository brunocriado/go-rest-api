package config

import (
	"fmt"

	"github.com/joho/godotenv"
)

// TODO: Dynamically check if needs to load from file or from ENV VARS
func LoadConfig() error {
	if err := godotenv.Load(".env"); err != nil {
		return fmt.Errorf("loadconfig: error loading .env file: %w", err)
	}
	return nil
}

