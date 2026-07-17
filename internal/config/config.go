package config

import (
	"context"
	"log"

	"github.com/sethvargo/go-envconfig"
)

// Load -
func Load() *Config {
	var c Config
	ctx := context.Background()

	if err := envconfig.Process(ctx, &c); err != nil {
		log.Panic(err)
	}
	return &c
}

// Config -
type Config struct {
	DBHost     string `env:"DB_HOST,default=localhost"`
	DBUser     string `env:"DB_USER,default=root"`
	DBPass     string `env:"DB_PASS,default=password"`
	DBName     string `env:"DB_NAME,default=giphy"`
	HostAddr   string `env:"HTTP_ADDR,default=5432"`
	GOGiphyKey string `env:"GIPHY_API_KEY"`
}
