package domain

import (
	"fmt"

	"github.com/PavelLymin/university-diploma-backend/pkg/phone"
	"github.com/google/uuid"
)

type CreateChallengeRequest struct {
	RequestID           uuid.UUID `json:"request_id"`
	Phone               string    `json:"phone"`
	PersonalDataConsent bool      `json:"personal_data_consent"`
}

func NewCreateChallengeRequest(
	requestID uuid.UUID,
	phoneNumber string,
	personalDataConsent bool,
) (*CreateChallengeRequest, error) {
	request := &CreateChallengeRequest{
		RequestID:           requestID,
		Phone:               phoneNumber,
		PersonalDataConsent: personalDataConsent,
	}

	if err := request.Validate(); err != nil {
		return nil, err
	}

	return request, nil
}

func (r CreateChallengeRequest) Validate() error {
	if r.RequestID == uuid.Nil {
		return fmt.Errorf("%w: request ID is empty", ErrEmptyRequestID)
	}

	if _, err := phone.NormalizePhone(r.Phone, "ZZ"); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPhone, err)
	}

	if !r.PersonalDataConsent {
		return fmt.Errorf(
			"%w: personal data consent was not granted",
			ErrConsentRequired,
		)
	}

	return nil
}

type ResendChallengeRequest struct {
	RequestID   uuid.UUID `json:"requestId"`
	ChallengeID uuid.UUID `json:"challengeId"`
}

func NewResendChallengeRequest(
	requestID uuid.UUID,
	challengeID uuid.UUID,
) (*ResendChallengeRequest, error) {
	request := &ResendChallengeRequest{
		RequestID:   requestID,
		ChallengeID: challengeID,
	}

	if err := request.Validate(); err != nil {
		return nil, err
	}

	return request, nil
}

func (r ResendChallengeRequest) Validate() error {
	if r.RequestID == uuid.Nil {
		return fmt.Errorf("%w: request ID is empty", ErrEmptyRequestID)
	}

	if r.ChallengeID == uuid.Nil {
		return fmt.Errorf("%w: challenge ID is empty", ErrEmptyChallengeID)
	}

	return nil
}

type VerifyRequest struct {
	Code string `json:"code"`
}

func NewVerifyRequest(code string) (*VerifyRequest, error) {
	request := &VerifyRequest{Code: code}

	if err := request.Validate(); err != nil {
		return nil, err
	}

	return request, nil
}

func (r VerifyRequest) Validate() error {
	if len(r.Code) != 6 {
		return fmt.Errorf(
			"%w: expected exactly 6 ASCII digits, got %d bytes",
			ErrInvalidOTPFormat,
			len(r.Code),
		)
	}

	for i, digit := range r.Code {
		if digit < '0' || digit > '9' {
			return fmt.Errorf(
				"%w: non-digit character at byte offset %d",
				ErrInvalidOTPFormat,
				i,
			)
		}
	}

	return nil
}
