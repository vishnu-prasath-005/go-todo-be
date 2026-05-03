package config

import (
	"fmt"
	"log"

	"github.com/caarlos0/env/v10"
	"github.com/joho/godotenv"
)

type AppConfig struct {
	Db   DbConfig
	Auth AuthConfig
}

func LoadConfig() *AppConfig {

	if err := godotenv.Load(); err != nil {
		fmt.Println("Env file is not founded")

	}
	cfg := &AppConfig{}

	if err := env.Parse(cfg); err != nil {
		log.Fatalf("Failed to parse the env: %v", err)
		return cfg
	}

	return cfg

}
