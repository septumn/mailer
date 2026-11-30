package domain

import (
	"unicode/utf8"
)

// ValidateLength checks that the string rune length is within the [min, max] range.
func ValidateLength(str string, min, max int) error {
	length := utf8.RuneCountInString(str)

	if length <= min {
		return ErrTooShort
	}

	if length >= max {
		return ErrTooLong
	}

	return nil
}
