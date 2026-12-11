package site

import (
	"html"
	"net/http"
	"regexp"
	"strings"
	"testing"
)

func TestBotsLandingHasKeyContent(t *testing.T) {
	s := newTestServer(t)
	code, body := get(t, s, "/ai-nlp-bots")
	if code != http.StatusOK {
		t.Fatalf("GET /ai-nlp-bots = %d, want 200", code)
	}
	for _, want := range []string{
		`class="page-stage on-stage"`, "berteraskan NLP", "buka 24 jam",
		"Daftar Percuma", "Log Masuk", `href="/daftar?next=/ai-nlp-bots"`, `href="/log-masuk?next=/ai-nlp-bots"`,
		"BILIK", "Ask!Jea Educators", "Ask!Jea Sales &amp; Marketing", "Ask!Jea HR &amp; People Management", "Ask!Jea Pengurusan Stres",
		`href="/ai-nlp-bots/educators"`, `href="/ai-nlp-bots/sales-marketing"`, `href="/ai-nlp-bots/hr"`, `href="/ai-nlp-bots/stres"`,
		"Akaun percuma: 5 soalan sebulan untuk satu bot pilihan anda",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("bots landing missing %q", want)
		}
	}
}

// Every example question and the stress room's notice are on the landing page.
func TestBotsLandingShowsAllQuestionsAndNotice(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/ai-nlp-bots")
	for _, b := range bots {
		for _, q := range b.Examples {
			if !strings.Contains(body, html.EscapeString(q)) {
				t.Errorf("%s: example %q missing", b.Slug, q)
			}
		}
		if b.Notice != "" && !strings.Contains(body, html.EscapeString(b.Notice)) {
			t.Errorf("%s: notice missing", b.Slug)
		}
	}
}

func TestBotsLandingAssetsExist(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/ai-nlp-bots")
	for _, m := range regexp.MustCompile(`(?:src|href)="(/static/[^"]+)"`).FindAllStringSubmatch(body, -1) {
		if code, _ := get(t, s, m[1]); code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", m[1], code)
		}
	}
	if !strings.Contains(body, "/static/css/bots.css") {
		t.Error("bots.css not linked")
	}
}
