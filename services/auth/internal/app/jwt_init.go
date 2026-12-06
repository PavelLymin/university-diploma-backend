package app

import (
	"crypto/rsa"
	"fmt"

	"github.com/PavelLymin/university-diploma-backend/services/auth/internal/infrastructure/token/jwt"
)

func initJWTSigner() (*jwt.Signer, error) {
	cfg, err := jwt.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load JWT config: %w", err)
	}

	privateKey, err := jwt.LoadPrivateKey(cfg.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("load JWT private key: %w", err)
	}

	signer, err := jwt.NewSigner(
		privateKey,
		cfg.KeyID,
		cfg.Issuer,
		cfg.Audience,
		cfg.AccessTTL,
	)
	if err != nil {
		return nil, fmt.Errorf("create JWT signer: %w", err)
	}

	return signer, nil
}
func initJWTVerifier() (*jwt.Verifier, error) {
	cfg, err := jwt.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("load JWT config: %w", err)
	}

	publicKey, err := jwt.LoadPublicKey(cfg.PublicKeyPath)
	if err != nil {
		return nil, fmt.Errorf("load JWT public key: %w", err)
	}

	verifier, err := jwt.NewVerifier(
		map[string]*rsa.PublicKey{
			cfg.KeyID: publicKey,
		},
		cfg.Issuer,
		cfg.Audience,
	)
	if err != nil {
		return nil, fmt.Errorf("create JWT verifier: %w", err)
	}

	return verifier, nil
}
