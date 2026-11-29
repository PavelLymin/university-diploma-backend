package domain

type AccessClaims struct {
	TokenUse  string `json:"token_use"`
	UserID    string `json:"user_id"`
	SessionID string `json:"sid"`
}
