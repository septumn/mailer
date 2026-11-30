package task

import "errors"

// task errors
var (
	// recipient
	ErrEmptyRecipient   = errors.New("recipient is empty")
	ErrInvalidRecipient = errors.New("recipient is invalid")

	// template
	ErrEmptyTemplate   = errors.New("template is empty")
	ErrInvalidTemplate = errors.New("template is invalid")

	// data
	ErrEmptyName        = errors.New("name is empty")
	ErrInvalidName      = errors.New("name is invalid")
	ErrEmptyActionURL   = errors.New("action_url is empty")
	ErrInvalidActionURL = errors.New("action_url is invalid")
)
