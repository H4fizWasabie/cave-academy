package site

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// post sends a form POST to path, with the given cookies and extra headers.
func authPost(t *testing.T, s *Server, path string, form url.Values, cookies []*http.Cookie, hdr ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i+1 < len(hdr); i += 2 {
		req.Header.Set(hdr[i], hdr[i+1])
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func sessionOf(rec *httptest.ResponseRecorder) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session" {
			return c
		}
	}
	return nil
}

func signupForm(email string) url.Values {
	return url.Values{"name": {"Siti Aminah"}, "email": {email}, "password": {"rahsia123"}}
}

// signUp registers a user and returns the session cookie.
func signUp(t *testing.T, s *Server, email string) *http.Cookie {
	t.Helper()
	rec := authPost(t, s, "/daftar", signupForm(email), nil)
	c := sessionOf(rec)
	if rec.Code != http.StatusSeeOther || c == nil {
		t.Fatalf("signup = %d, cookie %v", rec.Code, c)
	}
	return c
}

func request(s *Server, path string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func TestSignupCreatesUserAndSession(t *testing.T) {
	s := newTestServer(t)
	rec := authPost(t, s, "/daftar", signupForm("  Siti@Example.COM "), nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/folder-saya?baharu=1" {
		t.Fatalf("signup = %d -> %q, want 303 -> /folder-saya?baharu=1", rec.Code, rec.Header().Get("Location"))
	}
	c := sessionOf(rec)
	if c == nil || len(c.Value) != 64 || !c.HttpOnly || c.SameSite != http.SameSiteLaxMode || c.Path != "/" || c.MaxAge != 30*24*3600 {
		t.Fatalf("bad session cookie: %+v", c)
	}
	if c.Secure {
		t.Error("cookie Secure over plain HTTP")
	}
	var email, hash, plan string
	if err := s.db.QueryRow(`SELECT email, password_hash, plan FROM users`).Scan(&email, &hash, &plan); err != nil {
		t.Fatal(err)
	}
	if email != "siti@example.com" || plan != "free" || hash == "rahsia123" || !strings.HasPrefix(hash, "$2") {
		t.Errorf("stored user = %q %q %q", email, plan, hash)
	}
	u := s.currentUserFromCookie(t, c)
	if u == nil || u.Name != "Siti Aminah" || u.Email != "siti@example.com" || u.Plan != "free" {
		t.Errorf("currentUser = %+v", u)
	}
}

// currentUserFromCookie is a test shortcut around currentUser.
func (s *Server) currentUserFromCookie(t *testing.T, c *http.Cookie) *User {
	t.Helper()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if c != nil {
		r.AddCookie(c)
	}
	return s.currentUser(r)
}

func TestSignupCookieSecureBehindHTTPS(t *testing.T) {
	s := newTestServer(t)
	// Caddy runs on this box, so the peer is loopback.
	rec := postFrom(s, "/daftar", signupForm("a@b.my"), "127.0.0.1:5", "X-Forwarded-Proto", "https")
	if c := sessionOf(rec); c == nil || !c.Secure {
		t.Errorf("cookie = %+v, want Secure", c)
	}
}

func TestSignupErrorsKeepValuesNeverPassword(t *testing.T) {
	s := newTestServer(t)
	signUp(t, s, "siti@example.com")
	cases := map[string]url.Values{
		"E-mel ini sudah berdaftar":    signupForm("SITI@example.com"),
		"sekurang-kurangnya 8 aksara":  {"name": {"Ali"}, "email": {"ali@example.com"}, "password": {"pendek1"}},
		"Sila masukkan nama":           {"name": {" "}, "email": {"ali@example.com"}, "password": {"rahsia123"}},
		"Sila masukkan e-mel yang sah": {"name": {"Ali"}, "email": {"bukan-emel"}, "password": {"rahsia123"}},
	}
	for want, form := range cases {
		rec := authPost(t, s, "/daftar", form, nil)
		body := rec.Body.String()
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(body, want) {
			t.Errorf("%q: code %d, body missing message", want, rec.Code)
		}
		if sessionOf(rec) != nil {
			t.Errorf("%q: session set on error", want)
		}
		if !strings.Contains(body, `value="`+form.Get("name")+`"`) && strings.TrimSpace(form.Get("name")) != "" {
			t.Errorf("%q: name not kept", want)
		}
		if strings.Contains(body, form.Get("password")) {
			t.Errorf("%q: password echoed back", want)
		}
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n != 1 {
		t.Errorf("%d users, want 1", n)
	}
}

func TestLogin(t *testing.T) {
	s := newTestServer(t)
	signUp(t, s, "siti@example.com")

	rec := authPost(t, s, "/log-masuk", url.Values{"email": {" SITI@example.com"}, "password": {"rahsia123"}}, nil)
	if rec.Code != http.StatusSeeOther || sessionOf(rec) == nil || s.currentUserFromCookie(t, sessionOf(rec)) == nil {
		t.Fatalf("login = %d, cookie %v", rec.Code, sessionOf(rec))
	}

	for _, form := range []url.Values{
		{"email": {"siti@example.com"}, "password": {"salah-salah"}},
		{"email": {"tiada@example.com"}, "password": {"rahsia123"}},
	} {
		rec := authPost(t, s, "/log-masuk", form, nil)
		body := rec.Body.String()
		if rec.Code != http.StatusUnauthorized || !strings.Contains(body, "E-mel atau kata laluan tidak betul") ||
			!strings.Contains(body, form.Get("email")) || strings.Contains(body, form.Get("password")) || sessionOf(rec) != nil {
			t.Errorf("bad login %v: code %d, cookie %v", form, rec.Code, sessionOf(rec))
		}
	}
}

func TestLogoutDeletesSessionAndCookie(t *testing.T) {
	s := newTestServer(t)
	c := signUp(t, s, "siti@example.com")

	rec := authPost(t, s, "/log-keluar", url.Values{}, []*http.Cookie{c})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/" {
		t.Fatalf("logout = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if cc := sessionOf(rec); cc == nil || cc.MaxAge >= 0 {
		t.Errorf("cookie not cleared: %+v", cc)
	}
	if s.currentUserFromCookie(t, c) != nil {
		t.Error("still logged in after logout")
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&n)
	if n != 0 {
		t.Errorf("%d session rows left", n)
	}
}

func TestLogoutPageAsksForConfirmation(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/log-keluar")
	if !strings.Contains(body, `method="post"`) || !strings.Contains(body, `action="/log-keluar"`) {
		t.Error("GET /log-keluar has no POST form")
	}
}

func TestNextRedirectIsLocalOnly(t *testing.T) {
	s := newTestServer(t)
	i := 0
	for next, want := range map[string]string{
		"/corporate-training?x=1": "/corporate-training?x=1",
		"":                        "/folder-saya?baharu=1",
		"https://evil.example/":   "/folder-saya?baharu=1",
		"//evil.example":          "/folder-saya?baharu=1",
		"/\\evil.example":         "/folder-saya?baharu=1",
		"evil":                    "/folder-saya?baharu=1",
	} {
		i++
		form := signupForm(fmt.Sprintf("u%d@example.com", i))
		form.Set("next", next)
		rec := postFrom(s, "/daftar", form, fmt.Sprintf("198.51.100.%d:1", i)) // own IP each: signups are rate limited per IP
		if got := rec.Header().Get("Location"); got != want {
			t.Errorf("next %q -> %q, want %q", next, got, want)
		}
	}
	// next survives a failed login and is passed on by a good one.
	signUp(t, s, "siti@example.com")
	form := url.Values{"email": {"siti@example.com"}, "password": {"rahsia123"}, "next": {"/produk-digital"}}
	if loc := authPost(t, s, "/log-masuk", form, nil).Header().Get("Location"); loc != "/produk-digital" {
		t.Errorf("login next = %q", loc)
	}
	form.Set("password", "salah-salah")
	if body := authPost(t, s, "/log-masuk", form, nil).Body.String(); !strings.Contains(body, `name="next" value="/produk-digital"`) {
		t.Error("failed login lost next")
	}
}

func TestExpiredSessionIsLoggedOut(t *testing.T) {
	s := newTestServer(t)
	c := signUp(t, s, "siti@example.com")
	if _, err := s.db.Exec(`UPDATE sessions SET expires_at = datetime('now', '-1 minute')`); err != nil {
		t.Fatal(err)
	}
	if s.currentUserFromCookie(t, c) != nil {
		t.Error("expired session still logs in")
	}
	if s.currentUserFromCookie(t, &http.Cookie{Name: "session", Value: "nope"}) != nil || s.currentUserFromCookie(t, nil) != nil {
		t.Error("unknown or missing cookie logs in")
	}
}

func TestRequireUserRedirectsToLogin(t *testing.T) {
	s := newTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/trainer/profil?a=1", nil)
	rec := httptest.NewRecorder()
	if u, ok := s.requireUser(rec, req); ok || u != nil {
		t.Fatal("requireUser ok while logged out")
	}
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != "/log-masuk?next=%2Ftrainer%2Fprofil%3Fa%3D1" {
		t.Errorf("requireUser = %d -> %q", rec.Code, loc)
	}

	c := signUp(t, s, "siti@example.com")
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	req.AddCookie(c)
	if u, ok := s.requireUser(httptest.NewRecorder(), req); !ok || u.Email != "siti@example.com" {
		t.Errorf("requireUser = %+v, %v", u, ok)
	}
}

func TestPostFromOtherOriginIsRejected(t *testing.T) {
	s := newTestServer(t)
	rec := authPost(t, s, "/daftar", signupForm("a@b.my"), nil, "Origin", "https://evil.example")
	if rec.Code != http.StatusForbidden || sessionOf(rec) != nil {
		t.Errorf("cross-origin POST = %d", rec.Code)
	}
	rec = authPost(t, s, "/daftar", signupForm("a@b.my"), nil, "Origin", "http://example.com") // httptest host
	if rec.Code != http.StatusSeeOther {
		t.Errorf("same-origin POST = %d", rec.Code)
	}
}

// The header offers log in and sign up, or the account of whoever is logged in.
func TestHeaderShowsAccountLinks(t *testing.T) {
	s := newTestServer(t)
	parts := func(body string) (header, footer string) {
		t.Helper()
		_, rest, ok1 := strings.Cut(body, "<header")
		header, _, ok2 := strings.Cut(rest, "</header>")
		_, footer, ok3 := strings.Cut(body, "<footer")
		if !ok1 || !ok2 || !ok3 {
			t.Fatal("page has no header or footer")
		}
		return header, footer
	}
	for path, want := range map[string]string{
		"/":   `<a href="/log-masuk">Log Masuk</a>`,
		"/en": `<a href="/en/log-masuk">Log In</a>`,
	} {
		_, body := get(t, s, path)
		header, footer := parts(body)
		for _, link := range []string{"/log-masuk\"", "/daftar\""} {
			if !strings.Contains(header, link) {
				t.Errorf("logged-out header of %s lacks %s", path, link)
			}
		}
		for _, bad := range []string{"Log Keluar", "Log Out", "/folder-saya"} {
			if strings.Contains(header, bad) {
				t.Errorf("logged-out header of %s has %q", path, bad)
			}
		}
		if !strings.Contains(footer, want) {
			t.Errorf("footer of %s lacks %s", path, want)
		}
	}
	c := signUp(t, s, "siti@example.com")
	header, footer := parts(request(s, "/", c).Body.String())
	if !strings.Contains(header, "Siti") || !strings.Contains(header, "Log Keluar") {
		t.Error("logged-in header should show first name and Log Keluar")
	}
	if strings.Contains(footer, "/log-masuk") {
		t.Error("logged-in footer still offers log in")
	}
}

// Signup asks for no bot. free_bot stays NULL (unrestricted) for the
// askjea.com import, even when an old form still posts one.
func TestSignupStoresNoBot(t *testing.T) {
	s := newTestServer(t)
	form := signupForm("ali@example.com")
	form.Set("bot", "hr")
	if rec := authPost(t, s, "/daftar", form, nil); rec.Code != http.StatusSeeOther {
		t.Fatalf("signup = %d", rec.Code)
	}
	signUp(t, s, "siti@example.com")
	var n int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM users WHERE free_bot IS NULL`).Scan(&n); err != nil || n != 2 {
		t.Errorf("%d users with free_bot NULL, want 2 (%v)", n, err)
	}
}

func TestAuthPagesSayAskJeaMoved(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string][]string{
		"/daftar":       {"Ask!Jea sudah berpindah ke", `href="https://askjea.com/log-masuk"`},
		"/log-masuk":    {"Ask!Jea sudah berpindah ke", `href="https://askjea.com/log-masuk"`},
		"/en/daftar":    {"Ask!Jea has moved to", `href="https://askjea.com/en/log-masuk"`},
		"/en/log-masuk": {"Ask!Jea has moved to", `href="https://askjea.com/en/log-masuk"`},
	} {
		_, body := get(t, s, path)
		for _, w := range want {
			if !strings.Contains(body, w) {
				t.Errorf("%s lacks %q", path, w)
			}
		}
		if strings.Contains(body, `name="bot"`) {
			t.Errorf("%s still asks for a bot", path)
		}
	}
}
