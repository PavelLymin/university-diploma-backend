package domain

import "errors"

var (
	// OTP Challenge
	ErrInvalidChallenge       = errors.New("invalid OTP challenge")
	ErrChallengeNotFound      = errors.New("OTP challenge not found")
	ErrChallengeExpired       = errors.New("OTP challenge expired")
	ErrInvalidOTP             = errors.New("invalid OTP code")
	ErrMaxAttemptsExceeded    = errors.New("maximum OTP attempts exceeded")
	ErrChallengeAlreadyActive = errors.New("an active OTP challenge already exists")
	ErrStaleChallenge         = errors.New("OTP challenge is no longer active")
	ErrOTPDeliveryFailed      = errors.New("OTP delivery failed")
	// User
	ErrEmptyUserID = errors.New("user ID must not be empty")
	// Session
	ErrSessionRequired          = errors.New("session is required")
	ErrSessionExpired           = errors.New("session has expired")
	ErrSessionAlreadyRevoked    = errors.New("session has already been revoked")
	ErrInvalidSessionTTL        = errors.New("session TTL must be positive")
	ErrInvalidSessionTimestamps = errors.New("invalid session timestamps")
	ErrEmptySessionID           = errors.New("session ID must not be empty")
	ErrSessionNotFound          = errors.New("session not found")
	// Refresh Token
	ErrRefreshTokenRequired             = errors.New("refresh token is required")
	ErrRefreshTokenExpired              = errors.New("refresh token has expired")
	ErrRefreshTokenNotYetValid          = errors.New("refresh token is not yet valid")
	ErrRefreshTokenAlreadyRevoked       = errors.New("refresh token has already been revoked")
	ErrRefreshTokenAlreadyConsumed      = errors.New("refresh token has already been consumed")
	ErrInvalidRefreshTokenTTL           = errors.New("refresh token TTL must be positive")
	ErrEmptyRefreshTokenID              = errors.New("refresh token ID must not be empty")
	ErrInvalidTokenHash                 = errors.New("invalid refresh token hash")
	ErrInvalidRefreshTokenState         = errors.New("refresh token state is inconsistent")
	ErrInvalidRefreshTokenTimestamps    = errors.New("invalid refresh token timestamps")
	ErrInvalidReplacementTokenID        = errors.New("invalid replacement refresh token ID")
	ErrRefreshTokenNotFound             = errors.New("refresh token not found")
	ErrRefreshTokenSessionMismatch      = errors.New("refresh token belongs to a different session")
	ErrRefreshTokenExceedsSessionExpiry = errors.New("refresh token expiration exceeds session expiration")
)
