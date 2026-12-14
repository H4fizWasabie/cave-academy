package site

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"
)

const person = "Mozilla/5.0 (X11; Linux x86_64) Firefox/120.0"

// visit sends one request, with a User-Agent, a Referer and cookies when given.
func visit(s *Server, method, path, ua, ref string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	if ref != "" {
		req.Header.Set("Referer", ref)
	}
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, req)
	return rec
}

func statViews(t *testing.T, s *Server, path string) (n int) {
	t.Helper()
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM stat_views WHERE path = ?`, path).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func statVisitors(t *testing.T, s *Server, key string) (n int) {
	t.Helper()
	if err := s.db.QueryRow(`SELECT COALESCE(SUM(n), 0) FROM stat_visitors WHERE key = ?`, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStatsCountsViewsAndVisitors(t *testing.T) {
	s := newTestServer(t)
	visit(s, "GET", "/", person, "")
	if v, u := statViews(t, s, "/"), statVisitors(t, s, "all"); v != 1 || u != 1 {
		t.Fatalf("first view: views %d visitors %d, want 1 and 1", v, u)
	}
	visit(s, "GET", "/", person, "")
	if v, u := statViews(t, s, "/"), statVisitors(t, s, "all"); v != 2 || u != 1 {
		t.Fatalf("repeat view: views %d visitors %d, want 2 and 1", v, u)
	}
	visit(s, "GET", "/", person+" Other", "")
	if u := statVisitors(t, s, "all"); u != 2 {
		t.Fatalf("other UA: visitors %d, want 2", u)
	}
}

func TestStatsNextDayCountsAgain(t *testing.T) {
	s := newTestServer(t)
	clock := time.Date(2026, 12, 14, 10, 0, 0, 0, klZone)
	s.chat.Now = func() time.Time { return clock }
	visit(s, "GET", "/", person, "")
	clock = clock.AddDate(0, 0, 1)
	visit(s, "GET", "/", person, "")
	if u := statVisitors(t, s, "all"); u != 2 {
		t.Fatalf("same visitor on two days: %d, want 2", u)
	}
}

func TestStatsSkips(t *testing.T) {
	s := newTestServer(t)
	for _, c := range []struct{ method, path, ua string }{
		{"GET", "/", "Googlebot/2.1"},
		{"GET", "/", "curl/8.0"},
		{"GET", "/", "WhatsApp/2.23"},
		{"GET", "/", ""},
		{"GET", "/static/css/base.css", person},
		{"HEAD", "/", person},
		{"GET", "/tiada-halaman-ini", person},
		{"GET", "/healthz", person},
		{"GET", "/robots.txt", person},
		{"GET", "/admin", person},
	} {
		visit(s, c.method, c.path, c.ua, "")
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM stat_views`).Scan(&n)
	if n != 0 {
		t.Errorf("%d stat_views rows from requests that should not count", n)
	}
	if u := statVisitors(t, s, "all"); u != 0 {
		t.Errorf("%d visitors from requests that should not count", u)
	}
}

func TestStatsSkipsAdmin(t *testing.T) {
	s := newTestServer(t)
	c := adminCookie(t, s, "a@example.com")
	visit(s, "GET", "/", person, "", c)
	if u := statViews(t, s, "/"); u != 0 {
		t.Errorf("an admin's view was counted")
	}
}

func TestStatsEnglishAndKeys(t *testing.T) {
	s := newTestServer(t)
	visit(s, "GET", "/en/pelan", person, "")
	visit(s, "GET", "/pelan", person, "")
	visit(s, "GET", "/ai-nlp-bots/hr", person, "")
	if statViews(t, s, "/en/pelan") != 1 || statViews(t, s, "/pelan") != 1 {
		t.Error("BM and EN pelan are not counted separately")
	}
	if statVisitors(t, s, "pelan") != 1 { // same person on both language versions: one visitor
		t.Errorf("pelan visitors = %d, want 1", statVisitors(t, s, "pelan"))
	}
	if statVisitors(t, s, "askjea") != 1 || statVisitors(t, s, "all") != 1 {
		t.Errorf("askjea %d all %d, want 1 and 1", statVisitors(t, s, "askjea"), statVisitors(t, s, "all"))
	}
}

func TestStatsReferrer(t *testing.T) {
	s := newTestServer(t)
	visit(s, "GET", "/", person, "https://www.Facebook.com/some/post?x=1")
	visit(s, "GET", "/", person, "http://example.com/pelan") // httptest's own host
	visit(s, "GET", "/", person, "https://www.thecaveacademy.com/")
	visit(s, "GET", "/", person, "::bad")
	count := func(ref string) (n int) {
		s.db.QueryRow(`SELECT COALESCE(SUM(views), 0) FROM stat_views WHERE ref = ?`, ref).Scan(&n)
		return n
	}
	if count("facebook.com") != 1 || count("") != 3 {
		t.Errorf("facebook.com %d, direct %d; want 1 and 3", count("facebook.com"), count(""))
	}
}

func TestAdminStatsPage(t *testing.T) {
	s := newTestServer(t)
	if code := request(s, "/admin/statistik", signUp(t, s, "biasa@example.com")).Code; code != http.StatusNotFound {
		t.Errorf("non-admin = %d, want 404", code)
	}
	if rec := request(s, "/admin/statistik"); rec.Code != http.StatusSeeOther {
		t.Errorf("logged out = %d, want 303", rec.Code)
	}
	c := adminCookie(t, s, "admin@example.com")
	day := time.Now().In(klZone).Format("2006-01-02")
	for _, q := range []string{
		`INSERT INTO plans (name, price_sen, monthly_questions, days) VALUES ('Pro', 9900, 1000, 365)`,
		`INSERT INTO stat_visitors (day, key, n) VALUES ('` + day + `', 'all', 100), ('` + day + `', 'askjea', 40), ('` + day + `', 'pelan', 5)`,
		`INSERT INTO stat_views (day, path, ref, views) VALUES ('` + day + `', '/', '', 150), ('` + day + `', '/pelan', 'facebook.com', 20)`,
		`INSERT INTO users (name, email, password_hash, created_at) VALUES ('A', 'a@x.my', 'x', datetime('now')), ('B', 'b@x.my', 'x', datetime('now'))`,
		`INSERT INTO chat_messages (user_id, bot, role, content) SELECT id, 'hr', 'user', 'hi' FROM users WHERE email = 'a@x.my'`,
		`INSERT INTO chat_messages (user_id, bot, role, content) SELECT id, 'hr', 'user', 'hi' FROM users, (SELECT 1 UNION SELECT 2 UNION SELECT 3 UNION SELECT 4 UNION SELECT 5) WHERE email = 'b@x.my'`,
		`INSERT INTO subscriptions (user_id, plan_id, starts_at, ends_at, bcl_order) SELECT u.id, p.id, datetime('now'), datetime('now', '+365 days'), 'o1' FROM users u, plans p WHERE u.email = 'a@x.my' LIMIT 1`,
	} {
		if _, err := s.db.Exec(q); err != nil {
			t.Fatal(err, q)
		}
	}
	// d falls back to 7 when bad; 30 and 90 work.
	for _, d := range []string{"", "?d=7", "?d=30", "?d=90", "?d=1000", "?d=abc"} {
		rec := request(s, "/admin/statistik"+d, c)
		if rec.Code != http.StatusOK {
			t.Fatalf("d=%q = %d", d, rec.Code)
		}
		body := rec.Body.String()
		want := 7
		if d == "?d=30" {
			want = 30
		} else if d == "?d=90" {
			want = 90
		}
		if !strings.Contains(body, fmt.Sprintf("dalam %d hari ini", want)) {
			t.Errorf("d=%q: not a %d day period", d, want)
		}
		if strings.Contains(body, " style=") {
			t.Errorf("d=%q: inline style attribute in the page", d)
		}
	}
	body := request(s, "/admin/statistik", c).Body.String()
	for label, n := range map[string]int{
		"Pelawat laman": 100, "Buka halaman Ask!Jea": 40, "Daftar akaun": 3, "Tanya soalan pertama": 2,
		"Guna semua soalan percuma": 1, "Buka halaman Pelan": 5, "Bayar": 1,
	} {
		re := regexp.MustCompile(regexp.QuoteMeta(label) + `</span><progress[^>]*></progress><span class="num">` + fmt.Sprint(n) + `[ <]`)
		if !re.MatchString(body) {
			t.Errorf("funnel step %q = %d not found", label, n)
		}
	}
	for _, want := range []string{"Tiada data tempoh sebelumnya", "1.7 halaman setiap pelawat", "3.0% daripada pelawat", "facebook.com", "Terus / WhatsApp", "RM99", "/pelan", `class="drop"`, "<rect "} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}
