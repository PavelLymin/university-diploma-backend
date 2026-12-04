package domain

import (
	"errors"
	"fmt"
	"math"
	"time"
)

var (
	// OTP Challenge
	ErrInvalidChallenge         = errors.New("invalid OTP challenge")
	ErrChallengeNotFound        = errors.New("OTP challenge not found")
	ErrChallengeExpired         = errors.New("OTP challenge expired")
	ErrInvalidOTP               = errors.New("invalid OTP code")
	ErrMaxAttemptsExceeded      = errors.New("maximum OTP attempts exceeded")
	ErrChallengeAlreadyActive   = errors.New("an active OTP challenge already exists")
	ErrStaleChallenge           = errors.New("OTP challenge is no longer active")
	ErrOTPDeliveryFailed        = errors.New("OTP delivery failed")
	ErrInvalidChallengeResponse = errors.New("invalid OTP challenge response")
	// OTP Request Validation and Idempotency
	ErrRateLimited              = errors.New("OTP operation is rate limited")
	ErrIdempotencyConflict      = errors.New("request_id was already used with different parameters")
	ErrConsentRequired          = errors.New("personal data consent is required")
	ErrInvalidOTPFormat         = errors.New("invalid OTP format")
	ErrEmptyRequestID           = errors.New("request ID must not be empty")
	ErrEmptyChallengeID         = errors.New("OTP challenge ID must not be empty")
	ErrEmptyCodeHash            = errors.New("OTP code hash cannot be empty")
	ErrInvalidPhone             = errors.New("invalid phone number")
	ErrIdempotencyResultExpired = errors.New("idempotency result challenge has expired")
	// User
	ErrEmptyUserID = errors.New("user ID must not be empty")
	// Session
	ErrSessionRequired              = errors.New("session is required")
	ErrSessionExpired               = errors.New("session has expired")
	ErrSessionAlreadyRevoked        = errors.New("session has already been revoked")
	ErrInvalidSessionTTL            = errors.New("session TTL must be positive")
	ErrInvalidSessionTimestamps     = errors.New("invalid session timestamps")
	ErrEmptySessionID               = errors.New("session ID must not be empty")
	ErrSessionNotFound              = errors.New("session not found")
	ErrInvalidSessionRevocationTime = errors.New("session revocation time is before session creation")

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
	// Rate Limiting
	ErrPhoneBlocked = errors.New("phone number is temporarily blocked")
)

const (
	RateLimitCodeResendTooEarly = "otp_resend_too_early"
	RateLimitCodePhoneBlocked   = "otp_phone_blocked"
)

type RateLimitError struct {
	Code              string
	RetryAfterSeconds int
	ResendAvailableAt *time.Time
	BlockedUntil      *time.Time
	ServerTime        time.Time
}

func (e *RateLimitError) Error() string {
	if e == nil {
		return ErrRateLimited.Error()
	}
	return fmt.Sprintf("%s: %s", ErrRateLimited, e.Code)
}

func (e *RateLimitError) Unwrap() error { return ErrRateLimited }

func NewRateLimitError(
	code string,
	serverTime time.Time,
	resendAt,
	blockedUntil *time.Time,
) *RateLimitError {
	serverTime = serverTime.UTC()

	var normalizedBlockedUntil *time.Time
	if blockedUntil != nil {
		t := blockedUntil.UTC()
		normalizedBlockedUntil = &t
	}

	var normalizedResendAt *time.Time
	if resendAt != nil {
		t := resendAt.UTC()
		normalizedResendAt = &t
	}

	var retryUntil *time.Time

	for _, candidate := range []*time.Time{
		normalizedBlockedUntil,
		normalizedResendAt,
	} {
		if candidate == nil || !candidate.After(serverTime) {
			continue
		}

		if retryUntil == nil || candidate.After(*retryUntil) {
			retryUntil = candidate
		}
	}

	retryAfter := 0
	if retryUntil != nil {
		retryAfter = int(math.Ceil(retryUntil.Sub(serverTime).Seconds()))
	}

	return &RateLimitError{
		Code:              code,
		RetryAfterSeconds: retryAfter,
		ResendAvailableAt: normalizedResendAt,
		BlockedUntil:      normalizedBlockedUntil,
		ServerTime:        serverTime,
	}
}
