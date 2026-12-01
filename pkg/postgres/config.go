package postgres

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	URL         string `env:"POSTGRES_URL,required"`
	MaxPoolSize int    `env:"POSTGRES_MAX_POOL_SIZE" envDefault:"10"`
	MinPoolSize int    `env:"POSTGRES_MIN_POOL_SIZE" envDefault:"1"`
}

func NewConfig() (Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to parse postgres config: %w", err)
	}

	return cfg, nil
}

func NewConfigMust() Config {
	cfg, err := NewConfig()

	if err != nil {
		panic(fmt.Errorf("failed to create postgres config: %v", err))
	}

	return cfg
}
