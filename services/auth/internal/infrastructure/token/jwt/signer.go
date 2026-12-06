package jwt

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrPrivateKeyRequired = errors.New("JWT private key is required")
	ErrInvalidRSAKey      = errors.New("JWT RSA key must be at least 2048 bits")
	ErrKeyIDRequired      = errors.New("JWT key ID is required")
	ErrIssuerRequired     = errors.New("JWT issuer is required")
	ErrAudienceRequired   = errors.New("JWT audience is required")
	ErrInvalidTTL         = errors.New("JWT access TTL must be positive")
)

type Signer struct {
	privateKey *rsa.PrivateKey
	keyID      string
	issuer     string
	audience   string
	ttl        time.Duration
}

func NewSigner(
	key *rsa.PrivateKey,
	keyID,
	issuer,
	audience string,
	ttl time.Duration,
) (*Signer, error) {
	switch {
	case key == nil:
		return nil, ErrPrivateKeyRequired
	case key.N == nil || key.N.BitLen() < 2048:
		return nil, ErrInvalidRSAKey
	case strings.TrimSpace(keyID) == "":
		return nil, ErrKeyIDRequired
	case strings.TrimSpace(issuer) == "":
		return nil, ErrIssuerRequired
	case strings.TrimSpace(audience) == "":
		return nil, ErrAudienceRequired
	case ttl <= 0:
		return nil, ErrInvalidTTL
	}

	if err := key.Validate(); err != nil {
		return nil, fmt.Errorf("validate JWT RSA key: %w", err)
	}

	return &Signer{
		privateKey: key,
		keyID:      keyID,
		issuer:     issuer,
		audience:   audience,
		ttl:        ttl,
	}, nil
}

func (s *Signer) AccessTTL() time.Duration {
	return s.ttl
}

func (s *Signer) IssueAccessToken(
	userID,
	sessionID uuid.UUID,
	now time.Time,
) (string, error) {
	if s == nil || s.privateKey == nil {
		return "", errors.New("JWT signer is not configured")
	}
	if userID == uuid.Nil || sessionID == uuid.Nil {
		return "", errors.New("JWT user ID and session ID are required")
	}
	if now.IsZero() {
		return "", errors.New("JWT issue time is required")
	}
	now = now.UTC()

	c := claims{
		TokenUse:  "access",
		SessionID: sessionID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{s.audience},
			ID:        uuid.NewString(),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	token.Header["kid"] = s.keyID
	return token.SignedString(s.privateKey)
}
