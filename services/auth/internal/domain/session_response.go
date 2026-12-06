package domain

import (
	"errors"
	"fmt"
	"math"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	ErrInvalidSessionResponse = errors.New("invalid session response")
	ErrInvalidTokenTTL        = errors.New("token TTL must be positive")
)

type SessionStatus string

const (
	SessionStatusAuthenticated SessionStatus = "authenticated"
)

func (s SessionStatus) IsValid() bool {
	switch s {
	case SessionStatusAuthenticated:
		return true
	default:
		return false
	}
}

type TokenType string

const (
	TokenTypeBearer TokenType = "Bearer"
)

func (t TokenType) IsValid() bool {
	switch t {
	case TokenTypeBearer:
		return true
	default:
		return false
	}
}

type SessionResponse struct {
	Status           SessionStatus `json:"status"`
	AccessToken      string        `json:"access_token"`
	RefreshToken     string        `json:"refresh_token"`
	TokenType        TokenType     `json:"token_type"`
	AccessExpiresIn  int64         `json:"access_expires_in"`
	RefreshExpiresIn int64         `json:"refresh_expires_in"`
}

func NewSessionResponse(
	status SessionStatus,
	access string,
	refresh string,
	tokenType TokenType,
	accessTTL time.Duration,
	refreshTTL time.Duration,
) (*SessionResponse, error) {
	if accessTTL <= 0 || refreshTTL <= 0 {
		return nil, ErrInvalidTokenTTL
	}

	response := &SessionResponse{
		Status:           status,
		AccessToken:      access,
		RefreshToken:     refresh,
		TokenType:        tokenType,
		AccessExpiresIn:  int64(math.Ceil(accessTTL.Seconds())),
		RefreshExpiresIn: int64(math.Ceil(refreshTTL.Seconds())),
	}

	if err := response.Validate(); err != nil {
		return nil, err
	}

	return response, nil
}

func (r *SessionResponse) Validate() error {
	if r == nil {
		return ErrInvalidSessionResponse
	}

	if !r.Status.IsValid() {
		return fmt.Errorf(
			"%w: unsupported status %q",
			ErrInvalidSessionResponse,
			r.Status,
		)
	}

	if !r.TokenType.IsValid() {
		return fmt.Errorf(
			"%w: unsupported token type %q",
			ErrInvalidSessionResponse,
			r.TokenType,
		)
	}

	if !isValidToken(r.AccessToken) {
		return fmt.Errorf(
			"%w: invalid access token",
			ErrInvalidSessionResponse,
		)
	}

	if !isValidToken(r.RefreshToken) {
		return fmt.Errorf(
			"%w: invalid refresh token",
			ErrInvalidSessionResponse,
		)
	}

	if r.AccessToken == r.RefreshToken {
		return fmt.Errorf(
			"%w: access and refresh tokens must be different",
			ErrInvalidSessionResponse,
		)
	}

	if r.AccessExpiresIn <= 0 || r.RefreshExpiresIn <= 0 {
		return ErrInvalidTokenTTL
	}

	return nil
}

func isValidToken(token string) bool {
	if token == "" || !utf8.ValidString(token) {
		return false
	}

	for _, char := range token {
		if unicode.IsSpace(char) || unicode.IsControl(char) {
			return false
		}
	}

	return true
}
