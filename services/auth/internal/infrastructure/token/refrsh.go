package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

func generateRefreshToken() (string, []byte, error) {
	var raw [32]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", nil, fmt.Errorf("generate refresh token: %w", err)
	}
	text := base64.RawURLEncoding.EncodeToString(raw[:])
	hash := sha256.Sum256([]byte(text))
	return text, hash[:], nil
}
