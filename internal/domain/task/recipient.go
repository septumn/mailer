package task

import (
	"mailer/internal/domain"
	"net/mail"
	"regexp"
	"strings"
)

// Recipient represents a recipient email address.
type Recipient string

// emailRegex validates the format of a recipient email address.
var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._+-]+@[a-zA-Z0-9-]+(\.[a-zA-Z0-9-]+)+$`)

// NewRecipient validates the raw input field and returns a valid [Recipient] value.
func NewRecipient(rawRecipient string) (Recipient, error) {
	trimmed := strings.ToLower(strings.TrimSpace(rawRecipient))

	if trimmed == "" {
		return "", ErrEmptyRecipient
	}

	if err := domain.ValidateLength(trimmed, 5, 254); err != nil {
		return "", ErrInvalidRecipient
	}

	if !emailRegex.MatchString(trimmed) {
		return "", ErrInvalidRecipient
	}

	addr, err := mail.ParseAddress(trimmed)
	if err != nil || addr.Address != trimmed {
		return "", ErrInvalidRecipient
	}

	return Recipient(trimmed), nil
}
