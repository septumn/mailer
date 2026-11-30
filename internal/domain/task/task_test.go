package task_test

import (
	"errors"
	"mailer/internal/domain/task"
	"strings"
	"testing"
)

func TestNewTask(t *testing.T) {
	rawRecipient := "    IVan.Petrov+work@example.com     "
	rawTemplate := "    VERIFY_EMAIL     "
	rawData := task.Data{
		Name:      "     Ivan   ",
		ActionURL: "     https://Example.com   ",
	}
	allowedScheme := "https"
	allowedHost := "Example.com"

	validTask, err := task.NewTask(
		rawRecipient,
		rawTemplate,
		rawData,
		allowedScheme,
		allowedHost,
	)

	if err != nil {
		t.Fatal(err)
	}

	wantRecipient := task.Recipient("ivan.petrov+work@example.com")
	if validTask.Recipient != wantRecipient {
		t.Errorf("Recipient = %q, want = %q", validTask.Recipient, wantRecipient)
	}

	wantTemplate := task.TemplateTypeVerifyEmail
	if validTask.Template != wantTemplate {
		t.Errorf("Template = %q, want =  %q", validTask.Template, wantTemplate)
	}

	wantData := task.Data{
		Name:      "Ivan",
		ActionURL: "https://Example.com",
	}
	if validTask.Data != wantData {
		t.Errorf("Data = %+v, want = %+v", validTask.Data, wantData)
	}
}

func TestNewTask_Errors(t *testing.T) {
	validData := task.Data{
		Name:      "Ivan",
		ActionURL: "https://example.com",
	}

	tests := []struct {
		name      string
		recipient string
		template  string
		data      task.Data
		wantErr   error
	}{
		{
			name:      "empty recipient",
			recipient: "   ",
			template:  "verify_email",
			data:      validData,
			wantErr:   task.ErrEmptyRecipient,
		},
		{
			name:      "invalid recipient",
			recipient: "not-an-email",
			template:  "verify_email",
			data:      validData,
			wantErr:   task.ErrInvalidRecipient,
		},
		{
			name:      "empty template",
			recipient: "ivan@example.com",
			template:  "",
			data:      validData,
			wantErr:   task.ErrEmptyTemplate,
		},
		{
			name:      "invalid template",
			recipient: "ivan@example.com",
			template:  "delete_account",
			data:      validData,
			wantErr:   task.ErrInvalidTemplate,
		},
		{
			name:      "empty name",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: "  ", ActionURL: "https://example.com"},
			wantErr:   task.ErrEmptyName,
		},
		{
			name:      "invalid name",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: strings.Repeat("a", 101), ActionURL: "https://example.com"},
			wantErr:   task.ErrInvalidName,
		},
		{
			name:      "empty action url",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: "Ivan", ActionURL: ""},
			wantErr:   task.ErrEmptyActionURL,
		},
		{
			name:      "invalid action url",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: "Ivan", ActionURL: "https://example.com" + strings.Repeat("a", 201)},
			wantErr:   task.ErrInvalidActionURL,
		},
		{
			name:      "wrong host in action url",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: "Ivan", ActionURL: "https://evil.com"},
			wantErr:   task.ErrInvalidActionURL,
		},
		{
			name:      "wrong scheme in action url",
			recipient: "ivan@example.com",
			template:  "verify_email",
			data:      task.Data{Name: "Ivan", ActionURL: "http://example.com"},
			wantErr:   task.ErrInvalidActionURL,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := task.NewTask(tt.recipient, tt.template, tt.data, "https", "example.com")
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("NewTask() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
