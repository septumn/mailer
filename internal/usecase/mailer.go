package usecase

import (
	"context"
	"fmt"
	"mailer/internal/domain/task"
)

// EmailSender defines the contract for sending emails.
type EmailSender interface {
	Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error
}

// MailerUseCase handles email sending workflows.
type MailerUseCase struct {
	emailSender EmailSender
}

// NewMailerUseCase creates a new [MailerUseCase] instance.
func NewMailerUseCase(emailSender EmailSender) *MailerUseCase {
	return &MailerUseCase{emailSender: emailSender}
}

// ProcessTask validates the incoming task data and sends an email to the recipient.
func (uc *MailerUseCase) ProcessTask(ctx context.Context, recipient, template string, data task.Data) error {
	// TODO: load allowedScheme and allowedHost from config.
	allowedScheme := "http"
	allowedHost := "localhost:3000"
	validTask, err := task.NewTask(recipient, template, data, allowedScheme, allowedHost)
	if err != nil {
		return fmt.Errorf("validate task: %w", err)
	}

	if err := uc.emailSender.Send(ctx, validTask.Recipient, validTask.Template, validTask.Data); err != nil {
		return fmt.Errorf("send email: %w", err)
	}

	return nil
}
