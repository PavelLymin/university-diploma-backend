package jwt

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	PrivateKeyPath string        `env:"JWT_PRIVATE_KEY_PATH"`
	PublicKeyPath  string        `env:"JWT_PUBLIC_KEY_PATH"`
	KeyID          string        `env:"JWT_KEY_ID"`
	Issuer         string        `env:"JWT_ISSUER"`
	Audience       string        `env:"JWT_AUDIENCE"`
	AccessTTL      time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
}

func NewConfig() (Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("failed to parse JWT config: %w", err)
	}

	cfg.PrivateKeyPath = strings.TrimSpace(cfg.PrivateKeyPath)
	cfg.PublicKeyPath = strings.TrimSpace(cfg.PublicKeyPath)
	cfg.KeyID = strings.TrimSpace(cfg.KeyID)
	cfg.Issuer = strings.TrimSpace(cfg.Issuer)
	cfg.Audience = strings.TrimSpace(cfg.Audience)

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func NewConfigMust() Config {
	cfg, err := NewConfig()
	if err != nil {
		panic(fmt.Sprintf("failed to create JWT config: %v", err))
	}

	return cfg
}

func (c Config) Validate() error {
	switch {
	case c.PrivateKeyPath == "":
		return fmt.Errorf("JWT private key path is required")
	case c.PublicKeyPath == "":
		return fmt.Errorf("JWT public key path is required")
	case c.KeyID == "":
		return fmt.Errorf("JWT key ID is required")
	case c.Issuer == "":
		return fmt.Errorf("JWT issuer is required")
	case c.Audience == "":
		return fmt.Errorf("JWT audience is required")
	case c.AccessTTL <= 0:
		return fmt.Errorf("JWT access TTL must be positive")
	}

	return nil
}
