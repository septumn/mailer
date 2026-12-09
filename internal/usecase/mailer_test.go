package usecase_test

import (
	"context"
	"errors"
	"mailer/internal/domain"
	"mailer/internal/domain/task"
	"mailer/internal/usecase"
	"testing"
)

type mockEmailSender struct {
	sendFunc func(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error
	called   bool
}

func (m *mockEmailSender) Send(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
	m.called = true
	if m.sendFunc != nil {
		return m.sendFunc(ctx, recipient, template, data)
	}
	return nil
}

func TestMailerUseCase_ProcessTask(t *testing.T) {
	validData := task.Data{
		Name:      "Ivan",
		ActionURL: "http://localhost:3000/verify?token=123",
	}

	tests := []struct {
		name           string
		recipient      string
		template       string
		data           task.Data
		mockSendErr    error
		wantErr        error
		wantSendCalled bool
	}{
		{
			name:           "success",
			recipient:      "user@example.com",
			template:       "verify_email",
			data:           validData,
			mockSendErr:    nil,
			wantErr:        nil,
			wantSendCalled: true,
		},
		{
			name:           "validation error - empty recipient",
			recipient:      "",
			template:       "verify_email",
			data:           validData,
			mockSendErr:    nil,
			wantErr:        task.ErrEmptyRecipient,
			wantSendCalled: false,
		},
		{
			name:           "validation error - invalid action_url host",
			recipient:      "user@example.com",
			template:       "verify_email",
			data:           task.Data{Name: "Ivan", ActionURL: "https://evil.com"},
			mockSendErr:    nil,
			wantErr:        task.ErrInvalidActionURL,
			wantSendCalled: false,
		},
		{
			name:           "sender error",
			recipient:      "user@example.com",
			template:       "verify_email",
			data:           validData,
			mockSendErr:    domain.ErrFailedToSendEmail,
			wantErr:        domain.ErrFailedToSendEmail,
			wantSendCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSender := &mockEmailSender{
				sendFunc: func(ctx context.Context, recipient task.Recipient, template task.Template, data task.Data) error {
					return tt.mockSendErr
				},
			}

			cfg := usecase.Config{"localhost:3000", "http"}

			uc := usecase.NewMailerUseCase(mockSender, cfg)

			err := uc.ProcessTask(context.Background(), tt.recipient, tt.template, tt.data)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ProcessTask() error = %v, want = %v", err, tt.wantErr)
			}

			if mockSender.called != tt.wantSendCalled {
				t.Errorf("emailSender.Send called = %v, want = %v", mockSender.called, tt.wantSendCalled)
			}
		})
	}
}
