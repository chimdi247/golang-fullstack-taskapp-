package config

import (
	"strings"
	"testing"
	"time"
)

const goodSecret = "0123456789abcdef0123456789abcdef"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	t.Setenv("PORT", "")
	t.Setenv("SMTP_PORT", "")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "5000" || cfg.SMTP.Host != "smtp.gmail.com" || cfg.SMTP.Port != 587 {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.JWTTTL != 12*time.Hour || cfg.ResetTokenTTL != 30*time.Minute || cfg.BcryptCost != 12 {
		t.Fatalf("unexpected durations/cost: %+v", cfg)
	}
}

func TestLoadRejectsShortSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "too-short")
	t.Setenv("MONGODB_URI", "mongodb://localhost:27017")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Fatalf("expected a JWT_SECRET error, got %v", err)
	}
}

func TestLoadRequiresMongoURI(t *testing.T) {
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("MONGODB_URI", "")
	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "MONGODB_URI") {
		t.Fatalf("expected a MONGODB_URI error, got %v", err)
	}
}

func TestMemoryStoreForbiddenInProduction(t *testing.T) {
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("STORE", "memory")
	t.Setenv("ENV", "production")
	if _, err := Load(); err == nil {
		t.Fatal("STORE=memory must be rejected in production")
	}
}

func TestLoadParsesOverrides(t *testing.T) {
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("MONGODB_URI", "mongodb://x")
	t.Setenv("JWT_TTL", "15m")
	t.Setenv("FRONTEND_ORIGIN", "http://a.test, http://b.test")
	t.Setenv("SMTP_USER", "me@gmail.com")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.JWTTTL != 15*time.Minute {
		t.Fatalf("JWT_TTL not parsed: %v", cfg.JWTTTL)
	}
	if len(cfg.FrontendOrigins) != 2 || cfg.FrontendOrigins[1] != "http://b.test" {
		t.Fatalf("origins not parsed: %v", cfg.FrontendOrigins)
	}
	if cfg.SMTP.From != "me@gmail.com" {
		t.Fatalf("MAIL_FROM should default to SMTP_USER, got %q", cfg.SMTP.From)
	}
}

func TestLoadRejectsBadDuration(t *testing.T) {
	t.Setenv("JWT_SECRET", goodSecret)
	t.Setenv("MONGODB_URI", "mongodb://x")
	t.Setenv("JWT_TTL", "tomorrow")
	if _, err := Load(); err == nil {
		t.Fatal("expected an error for an invalid duration")
	}
}
