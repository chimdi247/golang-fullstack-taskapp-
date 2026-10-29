// Package config loads the runtime configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// SMTPConfig holds the outgoing mail settings. For Gmail use smtp.gmail.com:587 (STARTTLS) and an
// App Password (https://myaccount.google.com/apppasswords) - the normal account password is rejected.
type SMTPConfig struct {
	Host string
	Port int
	User string
	Pass string
	// From is the sender address. Gmail rewrites it to the authenticated account unless an alias is configured.
	From string
}

// Config is the complete application configuration.
type Config struct {
	Env  string
	Port string

	// Store selects the persistence layer: "mongo" (default) or "memory" (local experiments only).
	Store    string
	MongoURI string
	MongoDB  string

	JWTSecret     string
	JWTIssuer     string
	JWTTTL        time.Duration
	ResetTokenTTL time.Duration
	BcryptCost    int

	// AppURL is the public URL of the web app; it is used to build the password reset link in e-mails.
	AppURL string
	// FrontendOrigins are the browser origins allowed by CORS (comma separated in FRONTEND_ORIGIN).
	FrontendOrigins []string

	SMTP SMTPConfig

	// Per-IP, per-minute limits for the unauthenticated auth endpoints. 0 disables the limiter.
	LoginRateLimit    int
	RegisterRateLimit int
	ForgotRateLimit   int
}

const minSecretLength = 32

// Load reads the configuration from the environment and validates it.
func Load() (Config, error) {
	cfg := Config{
		Env:      get("ENV", "development"),
		Port:     get("PORT", "5000"),
		Store:    strings.ToLower(get("STORE", "mongo")),
		MongoURI: os.Getenv("MONGODB_URI"),
		MongoDB:  get("MONGODB_DB", "golang_db"),

		JWTSecret: os.Getenv("JWT_SECRET"),
		JWTIssuer: get("JWT_ISSUER", "taskapp"),
		AppURL:    strings.TrimRight(get("APP_URL", "http://localhost:5173"), "/"),

		SMTP: SMTPConfig{
			Host: get("SMTP_HOST", "smtp.gmail.com"),
			User: os.Getenv("SMTP_USER"),
			Pass: os.Getenv("SMTP_PASS"),
		},
	}
	cfg.SMTP.From = get("MAIL_FROM", cfg.SMTP.User)

	var err error
	if cfg.JWTTTL, err = duration("JWT_TTL", 12*time.Hour); err != nil {
		return cfg, err
	}
	if cfg.ResetTokenTTL, err = duration("RESET_TOKEN_TTL", 30*time.Minute); err != nil {
		return cfg, err
	}
	if cfg.BcryptCost, err = integer("BCRYPT_COST", 12); err != nil {
		return cfg, err
	}
	if cfg.SMTP.Port, err = integer("SMTP_PORT", 587); err != nil {
		return cfg, err
	}
	if cfg.LoginRateLimit, err = integer("LOGIN_RATE_LIMIT", 10); err != nil {
		return cfg, err
	}
	if cfg.RegisterRateLimit, err = integer("REGISTER_RATE_LIMIT", 10); err != nil {
		return cfg, err
	}
	if cfg.ForgotRateLimit, err = integer("FORGOT_RATE_LIMIT", 5); err != nil {
		return cfg, err
	}

	origins := get("FRONTEND_ORIGIN", "http://localhost:5173")
	for _, o := range strings.Split(origins, ",") {
		if o = strings.TrimSpace(o); o != "" {
			cfg.FrontendOrigins = append(cfg.FrontendOrigins, o)
		}
	}

	return cfg, cfg.Validate()
}

// Validate rejects configurations that would be insecure or unusable.
func (c Config) Validate() error {
	if len(c.JWTSecret) < minSecretLength {
		return fmt.Errorf("JWT_SECRET must be set and at least %d characters long (generate one with: openssl rand -hex 32)", minSecretLength)
	}
	if c.BcryptCost < 4 || c.BcryptCost > 31 {
		return errors.New("BCRYPT_COST must be between 4 and 31")
	}
	switch c.Store {
	case "mongo":
		if c.MongoURI == "" {
			return errors.New("MONGODB_URI is required when STORE=mongo")
		}
	case "memory":
		if c.Env == "production" {
			return errors.New("STORE=memory is not allowed in production")
		}
	default:
		return fmt.Errorf("unknown STORE %q (use mongo or memory)", c.Store)
	}
	if c.JWTTTL <= 0 || c.ResetTokenTTL <= 0 {
		return errors.New("JWT_TTL and RESET_TOKEN_TTL must be positive")
	}
	return nil
}

func get(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func integer(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return n, nil
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration such as 15m or 12h: %w", key, err)
	}
	return d, nil
}
