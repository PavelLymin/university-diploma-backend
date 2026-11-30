package usecase

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type OTPConfig struct {
	ChallengeTTL   time.Duration `env:"OTP_CHALLENGE_TTL" envDefault:"5m"`
	ResendCooldown time.Duration `env:"OTP_RESEND_COOLDOWN" envDefault:"60s"`
	BlockDuration  time.Duration `env:"OTP_BLOCK_DURATION" envDefault:"15m"`
	IdempotencyTTL time.Duration `env:"OTP_IDEMPOTENCY_TTL" envDefault:"24h"`
	MaxAttempts    int           `env:"OTP_MAX_ATTEMPTS" envDefault:"5"`
}

func NewOTPConfig() (OTPConfig, error) {
	var cfg OTPConfig
	if err := env.Parse(&cfg); err != nil {
		return OTPConfig{}, fmt.Errorf("failed to parse otp config: %w", err)
	}
	return cfg, nil
}

func NewOTPConfigMust() OTPConfig {
	cfg, err := NewOTPConfig()
	if err != nil {
		panic(fmt.Sprintf("failed to create otp config: %v", err))
	}
	return cfg
}

func (c OTPConfig) Validate() error {
	if c.ChallengeTTL <= 0 {
		return fmt.Errorf("challenge ttl must be positive")
	}
	if c.ResendCooldown < 0 {
		return fmt.Errorf("resend cooldown must be positive")
	}
	if c.BlockDuration <= 0 {
		return fmt.Errorf("block duretion must be positive")
	}
	if c.IdempotencyTTL <= 0 {
		return fmt.Errorf("idempotency ttl must be positive")
	}
	if c.MaxAttempts < 1 {
		return fmt.Errorf("max attempts must be positive")
	}
	if c.ResendCooldown >= c.ChallengeTTL {
		return fmt.Errorf(
			"resend cooldown must be shorter than challenge TTL",
		)
	}
	return nil
}
