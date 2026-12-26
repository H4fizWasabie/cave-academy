package site

import (
	"strings"
	"testing"
)

func TestPlanHelpers(t *testing.T) {
	for in, want := range map[string]int{"29": 2900, "29.5": 2950, "29.50": 2950, " 0.99 ": 99} {
		if got, ok := parseRM(in); !ok || got != want {
			t.Errorf("parseRM(%q) = %d, %v", in, got, ok)
		}
	}
	for _, in := range []string{"", "-1", "1,000", "1.234", "1.", "RM5", "abc"} {
		if _, ok := parseRM(in); ok {
			t.Errorf("parseRM(%q) accepted", in)
		}
	}
	for link, want := range map[string]bool{
		"https://merchant.bcl.my/form/pro": true, "https://bcl.my/form/pro/": true, "http://m.bcl.my/form/x": false,
		"https://evil.com/form/x": false, "https://bcl.my.evil.com/form/x": false, "https://bcl.my/": false, "https://u:p@m.bcl.my/form/x": false, "javascript:alert(1)": false,
	} {
		if validBCLLink(link) != want {
			t.Errorf("validBCLLink(%q) = %v, want %v", link, !want, want)
		}
	}
	if bclSlug("https://M.bcl.my/form/Pro-Bulanan/?a=1") != "pro-bulanan" {
		t.Error("bclSlug")
	}
}

func TestConfigValidateBCL(t *testing.T) {
	ok := Config{Env: "production", BrevoKey: "k", BaseURL: "https://x.my", MailFrom: "A <a@b.my>"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("no BCL settings: %v", err)
	}
	both := ok
	both.BCLWebhookKey, both.BCLAPIToken = strings.Repeat("k", 32), "t"
	if err := both.Validate(); err != nil {
		t.Errorf("both set: %v", err)
	}
	for name, mod := range map[string]func(*Config){
		"key only":   func(c *Config) { c.BCLWebhookKey = strings.Repeat("k", 32) },
		"token only": func(c *Config) { c.BCLAPIToken = "t" },
		"short key":  func(c *Config) { c.BCLWebhookKey, c.BCLAPIToken = "short", "t" },
	} {
		c := ok
		mod(&c)
		if c.Validate() == nil {
			t.Errorf("%s: production accepted it", name)
		}
	}
	dev := Config{BCLWebhookKey: "short"}
	if dev.Validate() != nil {
		t.Error("development refuses a BCL setting")
	}
	t.Setenv("BCL_WEBHOOK_KEY", "abc")
	t.Setenv("BCL_API_TOKEN", "tok")
	if c := ConfigFromEnv(); c.BCLWebhookKey != "abc" || c.BCLAPIToken != "tok" {
		t.Errorf("env not read: %+v", c)
	}
}

func TestHomeDoesNotLinkPelanYet(t *testing.T) {
	// home.html offers free sign-up and has no /pelan link.
	_, body := get(t, newTestServer(t), "/")
	if strings.Contains(body, `href="/pelan"`) || !strings.Contains(body, `href="/daftar?next=/ai-nlp-bots"`) {
		t.Error("home should offer free sign-up, not /pelan")
	}
}

func TestPlanQuotaLine(t *testing.T) {
	if q := (Plan{MonthlyQuestions: 1000}).Quota(); q != "1000 soalan sebulan" {
		t.Errorf("Quota() = %q", q)
	}
	if q := (Plan{}).Quota(); q != "Soalan tanpa had setiap bulan" {
		t.Errorf("unlimited Quota() = %q", q)
	}
}
