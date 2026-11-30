package task

import (
	"strings"
)

// Template represents a base template type.
type Template string

// Supported actions based on a [Template].
const (
	TemplateTypeVerifyEmail    Template = "verify_email"
	TemplateTypeChangeEmail    Template = "change_email"
	TemplateTypeChangePassword Template = "change_password"
)

// NewTemplate validates the raw input field and returns a valid [Template] value.
func NewTemplate(rawTemplate string) (Template, error) {
	trimmed := Template(strings.ToLower(strings.TrimSpace(rawTemplate)))

	if trimmed == "" {
		return "", ErrEmptyTemplate
	}

	switch trimmed {
	case TemplateTypeVerifyEmail, TemplateTypeChangeEmail, TemplateTypeChangePassword:
		return trimmed, nil
	default:
		return "", ErrInvalidTemplate
	}
}
