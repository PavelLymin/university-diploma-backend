package jwt

import "github.com/golang-jwt/jwt/v5"

type claims struct {
	TokenUse  string `json:"token_use"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}
