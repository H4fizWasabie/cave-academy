package site

import (
	"fmt"
	"net/http"
	"net/http/httptest"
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
	s.clock = func() time.Time { return clock }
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

func TestStatsEnglish(t *testing.T) {
	s := newTestServer(t)
	visit(s, "GET", "/en/tentang-kami", person, "")
	visit(s, "GET", "/tentang-kami", person, "")
	if statViews(t, s, "/en/tentang-kami") != 1 || statViews(t, s, "/tentang-kami") != 1 {
		t.Error("BM and EN pages are not counted separately")
	}
	if u := statVisitors(t, s, "all"); u != 1 || count(t, s, "stat_visitors") != 1 { // one person, one key
		t.Errorf("visitors %d in %d rows, want 1 in 1", u, count(t, s, "stat_visitors"))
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
		if !strings.Contains(body, fmt.Sprintf(`?d=%d" aria-current="true"`, want)) {
			t.Errorf("d=%q: not a %d day period", d, want)
		}
		if strings.Contains(body, " style=") {
			t.Errorf("d=%q: inline style attribute in the page", d)
		}
	}
	body := request(s, "/admin/statistik", c).Body.String()
	// The old "askjea" and "pelan" rows are not added to the visitors.
	for label, n := range map[string]string{"Pelawat": "100", "Paparan halaman": "170", "Akaun baharu": "3", "Bayaran Ask!Jea Pro": "1"} {
		if card := `<span class="adm-card__label">` + label + `</span><span class="adm-card__num">` + n + `</span>`; !strings.Contains(body, card) {
			t.Errorf("card %q = %s not found", label, n)
		}
	}
	if strings.Contains(body, "Corong") || strings.Contains(body, "<progress") {
		t.Error("the removed funnel is still shown")
	}
	for _, want := range []string{"Tiada data tempoh sebelumnya", "1.7 halaman setiap pelawat", "3.0% daripada pelawat", "facebook.com", "Terus / WhatsApp", "RM99", "/pelan", "<rect "} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
}
