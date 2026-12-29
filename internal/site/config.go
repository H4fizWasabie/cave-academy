package site

import (
	"fmt"
	"net/mail"
	"os"
	"strings"
)

// Config holds the runtime settings read from the environment (see docs/spec.md).
type Config struct {
	Env           string // "development" (default) or "production"; see Validate
	Addr          string
	DBPath        string
	BrevoKey      string
	MailFrom      string
	AdminEmail    string
	BaseURL       string // public origin for canonical links and the sitemap, no trailing slash
	IntroVideoURL string // intro video; empty hides the "(2 Minit)" video buttons
	BCLWebhookKey string // secret in the BCL webhook path (bcl.go); under 32 chars or unset = webhook off
	BCLAPIToken   string // reads each order back from BCL's API; the webhook needs it too
	BCLAPIURL     string // BCL API base; "" = https://bcl.my/api (tests point it at a fake)
	BCLAcceptTest bool   // BCL_ACCEPT_TEST=1: grant BCL Test Mode orders too; staging only, refused in production
}

// ConfigFromEnv reads the environment and fills in the spec's defaults.
func ConfigFromEnv() Config {
	appEnv := env("APP_ENV", "development")
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" && appEnv != "production" {
		baseURL = "https://thecaveacademy.com" // production must set it: Validate refuses an empty one
	}
	return Config{
		Env:           appEnv,
		Addr:          env("ADDR", ":8080"),
		DBPath:        env("DB_PATH", "cave-academy.db"),
		BrevoKey:      os.Getenv("BREVO_API_KEY"),
		MailFrom:      env("MAIL_FROM", "The Cave Academy <noreply@thecaveacademy.com>"),
		AdminEmail:    env("ADMIN_EMAIL", "adam.caveconsult@gmail.com"),
		BaseURL:       strings.TrimRight(baseURL, "/"),
		IntroVideoURL: os.Getenv("INTRO_VIDEO_URL"),
		BCLWebhookKey: os.Getenv("BCL_WEBHOOK_KEY"),
		BCLAPIToken:   os.Getenv("BCL_API_TOKEN"),
		BCLAPIURL:     os.Getenv("BCL_API_URL"),
		BCLAcceptTest: os.Getenv("BCL_ACCEPT_TEST") == "1",
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// Validate refuses a production start with missing secrets or a bad sender, so
// a half-configured deploy fails loudly instead of silently dropping mail. Development keeps the fallbacks.
func (c Config) Validate() error {
	switch c.Env {
	case "development", "":
		return nil
	case "production":
		if c.BCLAcceptTest {
			return fmt.Errorf("APP_ENV=production: BCL_ACCEPT_TEST would grant plans for unpaid Test Mode orders")
		}
	default:
		return fmt.Errorf("APP_ENV %q: want development or production", c.Env)
	}
	var missing []string
	for _, k := range []struct{ name, val string }{{"BREVO_API_KEY", c.BrevoKey}, {"BASE_URL", c.BaseURL}} {
		if k.val == "" {
			missing = append(missing, k.name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("APP_ENV=production but %s not set", strings.Join(missing, ", "))
	}
	if _, err := mail.ParseAddress(c.MailFrom); err != nil {
		return fmt.Errorf("MAIL_FROM %q: %w", c.MailFrom, err)
	}
	// BCL signs no webhook: the key guards the address and the token confirms every order, so neither works alone.
	if (c.BCLWebhookKey == "") != (c.BCLAPIToken == "") {
		return fmt.Errorf("APP_ENV=production: set BCL_WEBHOOK_KEY and BCL_API_TOKEN together or neither")
	}
	if c.BCLWebhookKey != "" && len(c.BCLWebhookKey) < minBCLKey {
		return fmt.Errorf("BCL_WEBHOOK_KEY must be at least %d characters", minBCLKey)
	}
	return nil
}
