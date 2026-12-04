package sms

import "context"

type IOTPDelivery interface {
	SendOTP(
		ctx context.Context,
		phone, code string,
	) error
}

type OTPDelivery struct {
}

func (d *OTPDelivery) SendOTP(
	ctx context.Context,
	phone, code string,
) error {
	return nil
}
