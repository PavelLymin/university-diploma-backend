package usecase

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type AuthConfig struct {
	SessionTTL      time.Duration `env:"AUTH_SESSION_TTL" envDefault:"2160h"`
	RefreshTokenTTL time.Duration `env:"AUTH_REFRESH_TOKEN_TTL" envDefault:"720h"`
}

func NewAuthConfig() (AuthConfig, error) {
	var cfg AuthConfig
	if err := env.Parse(&cfg); err != nil {
		return AuthConfig{}, fmt.Errorf("failed to parse otp config: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return AuthConfig{}, err
	}
	return cfg, nil
}

func NewAuthConfigMust() AuthConfig {
	cfg, err := NewAuthConfig()
	if err != nil {
		panic(fmt.Sprintf("failed to create otp config: %v", err))
	}
	return cfg
}

func (c AuthConfig) Validate() error {
	if c.SessionTTL <= 0 {
		return fmt.Errorf("session TTL must be positive")
	}

	if c.RefreshTokenTTL <= 0 {
		return fmt.Errorf("refresh token TTL must be positive")
	}

	if c.RefreshTokenTTL > c.SessionTTL {
		return fmt.Errorf(
			"refresh token TTL must not exceed session TTL",
		)
	}

	return nil
}
