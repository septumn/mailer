package domain

import "errors"

// errors
var (
	// length validator
	ErrTooShort = errors.New("string is too short")
	ErrTooLong  = errors.New("string is too long")

	// infrastructure/smtp/sender
	ErrFailedToSendEmail = errors.New("failed to send email")
)
