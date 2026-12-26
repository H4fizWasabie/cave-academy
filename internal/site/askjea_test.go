package site

import (
	"net/http"
	"regexp"
	"strings"
	"testing"
)

// The old Ask!Jea addresses send every method to askjea.com in the same
// language with a 302, drop the query string and are not counted as views.
func TestAskJeaAddressesRedirect(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]string{
		"/ai-nlp-bots":                        "https://askjea.com/",
		"/ai-nlp-bots/":                       "https://askjea.com/",
		"/ai-nlp-bots/hr":                     "https://askjea.com/",
		"/ai-nlp-bots/hr/sesi-baharu":         "https://askjea.com/",
		"/en/ai-nlp-bots":                     "https://askjea.com/en",
		"/en/ai-nlp-bots/stres":               "https://askjea.com/en",
		"/en/ai-nlp-bots/hr/sesi-baharu":      "https://askjea.com/en",
		"/pelan":                              "https://askjea.com/pelan",
		"/en/pelan":                           "https://askjea.com/en/pelan",
		"/ai-nlp-bots/hr?sesi=1":              "https://askjea.com/",
		"/ai-nlp-bots//evil.example?x=%2F%2F": "",
		"/en/pelan?next=https://evil.example": "https://askjea.com/en/pelan",
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			rec := visit(s, method, path, person, "")
			if want == "" { // the mux first cleans a doubled slash, staying on this site
				if loc := rec.Header().Get("Location"); len(loc) < 2 || loc[0] != '/' || loc[1] == '/' {
					t.Errorf("%s %s -> %d %q, want a local redirect", method, path, rec.Code, loc)
				}
				continue
			}
			if rec.Code != http.StatusFound || rec.Header().Get("Location") != want {
				t.Errorf("%s %s = %d -> %q, want 302 -> %q", method, path, rec.Code, rec.Header().Get("Location"), want)
			}
		}
	}
	if n := count(t, s, "stat_views") + count(t, s, "stat_visitors"); n != 0 {
		t.Errorf("redirects were counted: %d stat rows", n)
	}
}

// The admin plans page is not caught by the /pelan redirect.
func TestAdminPelanIsNotRedirected(t *testing.T) {
	s := newTestServer(t)
	if rec := request(s, "/admin/pelan", adminCookie(t, s, "admin@example.com")); rec.Code != http.StatusOK {
		t.Errorf("/admin/pelan = %d, want 200", rec.Code)
	}
}

// No public page, in either language, links to the pages that moved.
func TestNoPublicPageLinksToMovedPages(t *testing.T) {
	s := newTestServer(t)
	c := signUp(t, s, "ana@example.com")
	if code := tpSave(t, s, c, tpForm("display_name", "Ana Alias")); code != http.StatusSeeOther {
		t.Fatalf("save profile = %d", code)
	}
	slug := tpSlug(t, s, "ana@example.com")
	tpSet(t, s, slug, "cave_trainer", true)
	pelan := regexp.MustCompile(`(?:href|action)="(?:/en)?/pelan`)
	for _, path := range []string{
		"/", "/corporate-training", "/produk-digital", "/tentang-kami", "/hubungi-kami",
		"/trainer-panel", "/trainer", "/trainer/" + slug, "/daftar", "/log-masuk", "/log-keluar",
		"/lupa-kata-laluan", "/reset-kata-laluan?token=x", "/dasar-privasi", "/terma", "/tiada-halaman",
	} {
		for _, p := range []string{path, strings.TrimSuffix("/en"+path, "/")} {
			_, body := get(t, s, p)
			if !strings.Contains(body, "</footer>") {
				t.Errorf("%s: not a full page", p)
			}
			if strings.Contains(body, "ai-nlp-bots") || pelan.MatchString(body) {
				t.Errorf("%s links to a moved page", p)
			}
		}
	}
}
