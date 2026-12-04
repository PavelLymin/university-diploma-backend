package domain

import (
	"encoding/base64"
	"errors"
)

var ErrInvalidRefreshToken = errors.New("invalid refresh token")

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func NewRefreshRequest(refreshToken string) (*RefreshRequest, error) {
	request := &RefreshRequest{RefreshToken: refreshToken}

	if err := request.Validate(); err != nil {
		return nil, err
	}

	return request, nil
}

func (r RefreshRequest) Validate() error {
	if r.RefreshToken == "" {
		return ErrInvalidRefreshToken
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(r.RefreshToken)
	if err != nil {
		return ErrInvalidRefreshToken
	}
	if len(decoded) != 32 {
		return ErrInvalidRefreshToken
	}
	if base64.RawURLEncoding.EncodeToString(decoded) != r.RefreshToken {
		return ErrInvalidRefreshToken
	}

	return nil
}
