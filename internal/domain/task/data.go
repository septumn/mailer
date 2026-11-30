package task

import (
	"mailer/internal/domain"
	"net/url"
	"strings"
)

// Data represents template parameters for a notification email.
type Data struct {
	Name      string
	ActionURL string
}

// NewData validates raw input fields and returns a valid [Data] value.
func NewData(rawData Data, allowedScheme, allowedHost string) (Data, error) {
	trimmedName := strings.TrimSpace(rawData.Name)
	trimmedActionURL := strings.TrimSpace(rawData.ActionURL)

	if trimmedName == "" {
		return Data{}, ErrEmptyName
	}

	if trimmedActionURL == "" {
		return Data{}, ErrEmptyActionURL
	}

	if err := domain.ValidateLength(trimmedName, 1, 100); err != nil {
		return Data{}, ErrInvalidName
	}

	if err := domain.ValidateLength(trimmedActionURL, 5, 200); err != nil {
		return Data{}, ErrInvalidActionURL
	}

	u, err := url.Parse(trimmedActionURL)
	if err != nil ||
		!strings.EqualFold(u.Scheme, allowedScheme) ||
		!strings.EqualFold(u.Host, allowedHost) {
		return Data{}, ErrInvalidActionURL
	}

	return Data{
		Name:      trimmedName,
		ActionURL: trimmedActionURL,
	}, nil
}
