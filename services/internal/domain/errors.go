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
)
