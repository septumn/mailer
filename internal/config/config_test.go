package config_test

import (
	"mailer/internal/config"
	"strings"
	"testing"
)

func TestNewConfig_Success(t *testing.T) {
	t.Setenv("ALLOWED_HOST", "  allowed host  ")
	t.Setenv("ALLOWED_SCHEME", `"allowed scheme"`)

	cfg, err := config.NewConfig()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.UseCase.AllowedHost != "allowed host" {
		t.Errorf("AllowedHost = %q, want = %q", cfg.UseCase.AllowedHost, "allowed host")
	}
	if cfg.UseCase.AllowedScheme != "allowed scheme" {
		t.Errorf("AllowedScheme = %q, want = %q", cfg.UseCase.AllowedScheme, "allowed scheme")
	}
}

func TestNewConfig_MissingVariable(t *testing.T) {
	t.Setenv("ALLOWED_HOST", "allowed host")

	_, err := config.NewConfig()
	if err == nil {
		t.Fatal("expected error when variable is missing, got nil")
	}

	wantErr := "missing required env variable (ALLOWED_SCHEME)"
	if !strings.Contains(err.Error(), wantErr) {
		t.Errorf("error = %q, want substring = %q", err.Error(), wantErr)
	}
}
