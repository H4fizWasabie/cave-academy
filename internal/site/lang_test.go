package site

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

// enPath is the English address of a Malay route path.
func enPath(p string) string { return langPath("en", p) }

func TestEveryPublicPageHasBothLanguages(t *testing.T) {
	s := newTestServer(t)
	for _, p := range sitemapPaths {
		for lang, url := range map[string]string{"ms": p, "en": enPath(p)} {
			code, body := get(t, s, url)
			if code != http.StatusOK {
				t.Errorf("GET %s = %d, want 200", url, code)
				continue
			}
			if want := `<html lang="` + lang + `"`; !strings.Contains(body, want) {
				t.Errorf("GET %s: missing %s", url, want)
			}
		}
	}
}

func TestHreflangCanonicalAndLocale(t *testing.T) {
	s := newTestServer(t)
	for _, tc := range []struct{ url, canonical, locale string }{
		{"/tentang-kami", "https://thecaveacademy.com/tentang-kami", "ms_MY"},
		{"/en/tentang-kami", "https://thecaveacademy.com/en/tentang-kami", "en_MY"},
		{"/", "https://thecaveacademy.com/", "ms_MY"},
		{"/en", "https://thecaveacademy.com/en", "en_MY"},
	} {
		_, body := get(t, s, tc.url)
		msPath := stripEN(tc.url)
		ms := "https://thecaveacademy.com" + msPath
		en := "https://thecaveacademy.com" + enPath(msPath)
		for _, want := range []string{
			`<link rel="canonical" href="` + tc.canonical + `">`,
			`<meta property="og:locale" content="` + tc.locale + `">`,
			`<link rel="alternate" hreflang="ms" href="` + ms + `">`,
			`<link rel="alternate" hreflang="en" href="` + en + `">`,
			`<link rel="alternate" hreflang="x-default" href="` + ms + `">`,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: missing %s", tc.url, want)
			}
		}
	}
}

func TestSitemapListsBothLanguages(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/sitemap.xml")
	for _, p := range sitemapPaths {
		for _, loc := range []string{"https://thecaveacademy.com" + p, "https://thecaveacademy.com" + enPath(p)} {
			if !strings.Contains(body, "<loc>"+loc+"</loc>") {
				t.Errorf("sitemap missing %s", loc)
			}
		}
	}
	if !strings.Contains(body, `hreflang="x-default" href="https://thecaveacademy.com/"`) {
		t.Error("sitemap has no x-default pair")
	}
}

func TestUnprefixedRoutesAre404UnderEN(t *testing.T) {
	s := newTestServer(t)
	for _, p := range []string{"/en/static/css/base.css", "/en/healthz", "/en/sitemap.xml", "/en/robots.txt", "/en/admin", "/en/bcl/webhook/x"} {
		if code, _ := get(t, s, p); code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", p, code)
		}
	}
	for _, p := range []string{"/static/css/base.css", "/healthz", "/sitemap.xml"} {
		if code, _ := get(t, s, p); code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", p, code)
		}
	}
	// Only "/en" itself is the prefix: "/english" is just an unknown Malay path.
	if code, body := get(t, s, "/english"); code != http.StatusNotFound || !strings.Contains(body, `<html lang="ms"`) {
		t.Errorf("GET /english = %d, want a Malay 404", code)
	}
	// The English 404 page is English and its switch goes home.
	code, body := get(t, s, "/en/tiada-halaman")
	if code != http.StatusNotFound || !strings.Contains(body, "Page not found") || !strings.Contains(body, `href="/en"`) {
		t.Errorf("GET /en/tiada-halaman = %d, want an English 404", code)
	}
}

func TestEnglishHomeLinksStayUnderEN(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/en")
	for _, want := range []string{
		`href="/en/tentang-kami"`, `href="/en/hubungi-kami"`, `href="/en/produk-digital"`, `href="/en/corporate-training"`,
		`href="/en/ai-nlp-bots"`, `href="/en/ai-nlp-bots/educators"`, `href="/en/ai-nlp-bots/stres"`, `href="/en/trainer-panel"`,
		`href="/en/log-masuk"`, `href="/en/daftar"`, `href="/en/daftar?next=/en/ai-nlp-bots"`, `href="/en/dasar-privasi"`,
		`action="/en/corporate-training#rfq"`, `href="#mula"`, `href="#bilik"`,
		`Request a Quote`, `Start Chatting`, `Home`, `Contact Us`,
		`Helps educators and parents understand behaviour`,
		`Befrienders KL on 03-7627 2929`, `call 999`,
		`<title>Home | The Cave Academy</title>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/en home missing %q", want)
		}
	}
	// Every internal link on the page is under /en (the BM link of the switch, static files and anchors aside).
	for _, m := range regexp.MustCompile(`(?:href|action)="(/[^"]*)"`).FindAllStringSubmatch(body, -1) {
		if h := m[1]; h != "/" && h != "/en" && !strings.HasPrefix(h, "/en/") && !strings.HasPrefix(h, "/static/") && !strings.HasPrefix(h, "/admin") {
			t.Errorf("/en home has a link outside /en: %s", h)
		}
	}
}

func TestLanguageLeftoverGuard(t *testing.T) {
	s := newTestServer(t)
	_, en := get(t, s, "/en")
	for _, bad := range []string{"Hubungi Kami", "Daftar", "Sila", " anda ", "Log Masuk", "Utama", "Mula Berbual", "Mohon Sebut Harga", "Tentang Kami", "Akaun percuma"} {
		if strings.Contains(en, bad) {
			t.Errorf("/en home still has Malay %q", bad)
		}
	}
	_, ms := get(t, s, "/")
	for _, bad := range []string{"Contact Us", "Sign Up", "Log In", "Request a Quote", "Start Chatting", "Skip to main content", "Privacy Policy"} {
		if strings.Contains(ms, bad) {
			t.Errorf("Malay home has English %q", bad)
		}
	}
}

func TestLanguageSwitch(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/")
	for _, want := range []string{
		`<nav class="lang" aria-label="Bahasa"><a href="/" aria-current="true">BM</a><a href="/en" lang="en" hreflang="en">EN</a></nav>`,
		`<li class="nav__lang"><span>Bahasa</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/ missing %q", want)
		}
	}
	_, body = get(t, s, "/en/tentang-kami")
	for _, want := range []string{
		`<nav class="lang" aria-label="Language"><a href="/tentang-kami" lang="ms" hreflang="ms">BM</a><a href="/en/tentang-kami" aria-current="true">EN</a></nav>`,
		`<li class="nav__lang"><span>Language</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/en/tentang-kami missing %q", want)
		}
	}
	// The query string travels with the switch.
	_, body = get(t, s, "/en/corporate-training?participants=40")
	if !strings.Contains(body, `<a href="/corporate-training?participants=40" lang="ms" hreflang="ms">BM</a>`) {
		t.Error("switch drops the query string")
	}
	// The back office is Malay only: no switch, no hreflang.
	c := signUp(t, s, "admin@example.com")
	s.db.Exec(`UPDATE users SET is_admin = 1 WHERE email = 'admin@example.com'`)
	if body := request(s, "/admin", c).Body.String(); strings.Contains(body, `class="lang"`) || strings.Contains(body, "hreflang") {
		t.Error("admin page shows a language switch")
	}
}

func TestEnglishRedirectsKeepPrefix(t *testing.T) {
	s := newTestServer(t)
	// Sign up with an explicit /en next, and with none.
	form := signupForm("a@example.com")
	form.Set("next", "/en/ai-nlp-bots/hr")
	if rec := authPost(t, s, "/en/daftar", form, nil); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/ai-nlp-bots/hr" {
		t.Errorf("signup next = %d -> %q, want /en/ai-nlp-bots/hr", rec.Code, rec.Header().Get("Location"))
	}
	if rec := authPost(t, s, "/en/daftar", signupForm("b@example.com"), nil); rec.Header().Get("Location") != "/en/ai-nlp-bots" {
		t.Errorf("signup default = %q, want /en/ai-nlp-bots", rec.Header().Get("Location"))
	}
	// Log in.
	login := map[string][]string{"email": {"a@example.com"}, "password": {"rahsia123"}, "next": {"/en/ai-nlp-bots/hr"}}
	if rec := authPost(t, s, "/en/log-masuk", login, nil); rec.Header().Get("Location") != "/en/ai-nlp-bots/hr" {
		t.Errorf("login = %d -> %q, want /en/ai-nlp-bots/hr", rec.Code, rec.Header().Get("Location"))
	}
	// Off-site and protocol-relative next are still refused, prefix or not.
	for _, bad := range []string{"https://evil.example/en/x", "//evil.example", "/\\evil.example"} {
		login["next"] = []string{bad}
		if rec := authPost(t, s, "/en/log-masuk", login, nil); rec.Header().Get("Location") != "/en/ai-nlp-bots" {
			t.Errorf("login next=%q went to %q", bad, rec.Header().Get("Location"))
		}
	}
	// A logged-out chat POST from an English bot page is sent to the English login with an English next.
	var rec *httptest.ResponseRecorder
	rec = authPost(t, s, "/en/ai-nlp-bots/hr", map[string][]string{"message": {"hai"}}, nil)
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != "/en/log-masuk?next=%2Fen%2Fai-nlp-bots%2Fhr" {
		t.Errorf("logged-out chat POST = %d -> %q", rec.Code, loc)
	}
	// Log out stays English.
	if rec := authPost(t, s, "/en/log-keluar", map[string][]string{}, nil); rec.Header().Get("Location") != "/en" {
		t.Errorf("logout = %q, want /en", rec.Header().Get("Location"))
	}
	// A bot in an /en next preselects on sign up.
	if body := request(s, "/en/daftar?next=/en/ai-nlp-bots/stres").Body.String(); !strings.Contains(body, `value="stres" checked`) {
		t.Error("/en next does not preselect the bot")
	}
	if botFromNext("/en/ai-nlp-bots/hr") != "hr" || botFromNext("/ai-nlp-bots/hr") != "hr" || botFromNext("/en/ai-nlp-bots/x") != "" {
		t.Error("botFromNext does not handle /en")
	}
}

func TestEnglishChromeOnLoggedInPages(t *testing.T) {
	s := newTestServer(t)
	c := signUp(t, s, "u@example.com")
	body := request(s, "/en", c).Body.String()
	for _, want := range []string{"Log Out", `action="/en/log-keluar"`} {
		if !strings.Contains(body, want) {
			t.Errorf("logged-in /en missing %q", want)
		}
	}
	if strings.Contains(body, "Log Keluar") {
		t.Error("logged-in /en has Malay Log Keluar")
	}
	if strings.Contains(body, `free">`) {
		t.Error("logged-in home shows the free-account line")
	}
}

func TestWhatsAppReadyMessage(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]string{
		"/":                      "https://wa.me/60123947200?text=Boleh%20saya%20tahu%20tentang%20Ask%21Jea%20ini%3F",
		"/en":                    "https://wa.me/60123947200?text=Could%20I%20find%20out%20more%20about%20Ask%21Jea%3F",
		"/hubungi-kami":          "?text=Boleh%20saya",
		"/en/corporate-training": "?text=Could%20I",
	} {
		_, body := get(t, s, path)
		if !strings.Contains(body, want) {
			t.Errorf("%s missing WhatsApp link %q", path, want)
		}
	}
}
