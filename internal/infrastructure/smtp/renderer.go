package smtp

import (
	"embed"
	"fmt"
	"html/template"
	"mailer/internal/domain/task"
	"strings"
)

//go:embed templates/*.html
var templateFS embed.FS

type templateMeta struct {
	file    string
	subject string
}

var templatesMap = map[task.Template]templateMeta{
	task.TemplateTypeVerifyEmail: {
		file:    "templates/verify_email.html",
		subject: "Верификация почты",
	},
	task.TemplateTypeChangeEmail: {
		file:    "templates/change_email.html",
		subject: "Смена почты",
	},
	task.TemplateTypeChangePassword: {
		file:    "templates/change_password.html",
		subject: "Смена пароля",
	},
}

type Renderer struct {
	parsed map[task.Template]*template.Template
}

func NewRenderer() (*Renderer, error) {
	parsed := make(map[task.Template]*template.Template, len(templatesMap))

	for tplName, meta := range templatesMap {
		tpl, err := template.ParseFS(templateFS, meta.file)
		if err != nil {
			return nil, fmt.Errorf("parse template %s: %w", tplName, err)
		}

		parsed[tplName] = tpl
	}

	return &Renderer{parsed: parsed}, nil
}

func (r *Renderer) Render(templateName task.Template, data task.Data) (subject, body string, err error) {
	meta, ok := templatesMap[templateName]
	if !ok {
		return "", "", fmt.Errorf("unknown template: %s", templateName)
	}

	var buffer strings.Builder
	if err := r.parsed[templateName].Execute(&buffer, data); err != nil {
		return "", "", fmt.Errorf("execute template %s: %w", templateName, err)
	}

	return meta.subject, buffer.String(), nil
}
