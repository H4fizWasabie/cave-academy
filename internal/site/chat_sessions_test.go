package site

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func (g *chatRig) sessions(t *testing.T) int {
	t.Helper()
	var n int
	if err := g.s.db.QueryRow(`SELECT COUNT(*) FROM chat_sessions`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// chatLog is the message log of a bot page: the "Sesi lepas" list also holds past questions.
func chatLog(body string) string {
	i := strings.Index(body, "data-log")
	return body[i : i+strings.Index(body[i:], "</main>")]
}

func (g *chatRig) sesiBaharu(slug string, c *http.Cookie, hdr ...string) int {
	return authPost(g.t, g.s, "/ai-nlp-bots/"+slug+"/sesi-baharu", url.Values{}, []*http.Cookie{c}, hdr...).Code
}

func TestSesiBaharuOpensASessionOnlyWhenTheCurrentOneHasMessages(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	g.send("hr", "Soalan pertama", c)
	rec := authPost(t, g.s, "/ai-nlp-bots/hr/sesi-baharu", url.Values{}, []*http.Cookie{c})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/ai-nlp-bots/hr" || g.sessions(t) != 2 {
		t.Fatalf("sesi-baharu = %d -> %q, %d sessions", rec.Code, rec.Header().Get("Location"), g.sessions(t))
	}
	g.sesiBaharu("hr", c) // the current session is empty now: nothing to open
	g.sesiBaharu("hr", c)
	if g.sessions(t) != 2 {
		t.Errorf("%d sessions after repeated clicks, want 2", g.sessions(t))
	}
	body := request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	if strings.Contains(chatLog(body), "Soalan pertama") || !strings.Contains(body, "data-welcome>") {
		t.Error("the new session shows the old messages, or not the welcome state")
	}
	g.send("hr", "Soalan kedua", c)
	if n := len(g.or.last()["messages"].([]any)); n != 2 {
		t.Errorf("%d messages sent, want 2 (no history in a new session)", n)
	}
}

func TestSesiBaharuIsGuarded(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	g.send("hr", "Soalan", c)
	if code := g.sesiBaharu("hr", c, "Origin", "https://evil.example"); code != http.StatusForbidden || g.sessions(t) != 1 {
		t.Errorf("cross-origin = %d, %d sessions", code, g.sessions(t))
	}
	rec := authPost(t, g.s, "/ai-nlp-bots/hr/sesi-baharu", url.Values{}, nil)
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/log-masuk?next=") || g.sessions(t) != 1 {
		t.Errorf("logged out = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if code := g.sesiBaharu("tiada", c); code != http.StatusNotFound {
		t.Errorf("unknown bot = %d", code)
	}
}

func TestNewSessionCostsNoQuestion(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	uid := g.userID(t, "siti@example.com")
	g.send("hr", "Soalan", c)
	before := g.s.remaining(&User{ID: uid})
	g.sesiBaharu("hr", c)
	if after := g.s.remaining(&User{ID: uid}); after != before || before != freeDaily-1 {
		t.Errorf("remaining %d -> %d", before, after)
	}
}

func TestCrisisReplyInANewSessionIsStillTheFixedReply(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	g.send("stres", "Saya penat", c)
	g.sesiBaharu("stres", c)
	calls := g.or.count()
	code, out := g.sendJSON("stres", "Saya nak mati", c)
	reply, _ := out["reply"].(string)
	if code != http.StatusOK || g.or.count() != calls {
		t.Fatalf("crisis send: %d %v, model calls %d -> %d", code, out, calls, g.or.count())
	}
	assertHelpLines(t, reply)
	body := request(g.s, "/ai-nlp-bots/stres", c).Body.String()
	if !strings.Contains(body, "bukan ahli terapi") || !strings.Contains(body, "Saya nak mati") || strings.Contains(chatLog(body), "Saya penat") {
		t.Error("the new session page lacks the notice or the stored crisis exchange, or shows the old session")
	}
}

func TestSesiLepasListsOwnSessionsNewestFirstMax20(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	signUp(t, g.s, "ali@example.com")
	uid, other := g.userID(t, "siti@example.com"), g.userID(t, "ali@example.com")
	long := strings.Repeat("é", 70)
	for i := 1; i <= 22; i++ {
		q := fmt.Sprintf("Soalan lepas %d", i)
		if i == 1 {
			q = long
		}
		g.seed(t, uid, "hr", fmt.Sprintf("2026-02-%02d 12:40:00", i), q, "jawapan")
	}
	g.seed(t, uid, "educators", "2026-02-20 12:40:00", "Soalan bot lain", "jawapan")
	g.seed(t, other, "hr", "2026-02-20 12:40:00", "Soalan orang lain", "jawapan")
	g.send("hr", "Soalan semasa", c)

	body := request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	if n := strings.Count(body, "?sesi="); n != 20 {
		t.Errorf("%d sessions listed, want 20", n)
	}
	for _, bad := range []string{"Soalan bot lain", "Soalan orang lain", "Soalan lepas 1<", "Soalan lepas 2<", "Soalan semasa</span>"} {
		if strings.Contains(body, bad) {
			t.Errorf("list contains %q", bad)
		}
	}
	if i, j := strings.Index(body, "Soalan lepas 22"), strings.Index(body, "Soalan lepas 21"); i < 0 || j < i {
		t.Error("list is not newest first")
	}
	if !strings.Contains(body, "<time>22 Feb 2026, 8:40 mlm</time>") { // 12:40 UTC is 20:40 in KL
		t.Error("list lacks the KL date and time")
	}
	if strings.Contains(request(g.s, "/ai-nlp-bots/educators", c).Body.String(), "Soalan lepas") {
		t.Error("another bot's page lists this bot's sessions")
	}
}

func TestSesiLepasTitleIsCutTo60Characters(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	g.seed(t, g.userID(t, "siti@example.com"), "hr", "2026-02-01 12:40:00", strings.Repeat("é", 70), "jawapan")
	body := request(g.s, "/ai-nlp-bots/hr", c).Body.String()
	if !strings.Contains(body, "<span>"+strings.Repeat("é", 60)+"…</span>") {
		t.Error("title not cut to 60 characters with an ellipsis")
	}
}

func TestPastSessionIsReadOnlyAndNotShareable(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	signUp(t, g.s, "ali@example.com")
	uid, other := g.userID(t, "siti@example.com"), g.userID(t, "ali@example.com")
	mine := g.seed(t, uid, "stres", "2026-02-02 01:14:00", "Soalan lama saya", "Jawapan lama saya")
	hr := g.seed(t, uid, "hr", "2026-02-02 01:14:00", "Soalan HR", "Jawapan HR")
	theirs := g.seed(t, other, "stres", "2026-02-02 01:14:00", "Soalan rahsia Ali", "Jawapan Ali")
	g.send("stres", "Soalan semasa", c)

	body := request(g.s, fmt.Sprintf("/ai-nlp-bots/stres?sesi=%d", mine), c).Body.String()
	for _, want := range []string{"Soalan lama saya", "Jawapan lama saya", "Sesi lepas, 2 Feb 2026, 9:14 pg.", "Untuk dibaca sahaja", "Kembali ke sesi semasa", "bukan ahli terapi", `aria-current="page"`} {
		if !strings.Contains(body, want) {
			t.Errorf("past session page lacks %q", want)
		}
	}
	for _, bad := range []string{"<textarea", "data-chips", "data-trim", "Soalan semasa"} {
		if strings.Contains(body, bad) {
			t.Errorf("past session page contains %q", bad)
		}
	}
	for name, path := range map[string]string{
		"another user's": fmt.Sprintf("/ai-nlp-bots/stres?sesi=%d", theirs),
		"another bot's":  fmt.Sprintf("/ai-nlp-bots/stres?sesi=%d", hr),
		"missing":        "/ai-nlp-bots/stres?sesi=9999",
		"not a number":   "/ai-nlp-bots/stres?sesi=abc",
	} {
		if rec := request(g.s, path, c); rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "Soalan rahsia Ali") {
			t.Errorf("%s session = %d", name, rec.Code)
		}
	}
}

func TestSesiTime(t *testing.T) {
	for in, want := range map[string]string{
		"2026-12-09 12:40:00": "9 Dis 2026, 8:40 mlm",   // KL 20:40
		"2026-12-02 01:14:00": "2 Dis 2026, 9:14 pg",    // KL 09:14
		"2026-11-27 16:02:00": "28 Nov 2026, 12:02 pg",  // KL 00:02, the next day
		"2026-03-10 04:05:00": "10 Mac 2026, 12:05 ptg", // KL 12:05
		"2026-03-10 10:59:00": "10 Mac 2026, 6:59 ptg",  // KL 18:59
		"2026-03-10 11:00:00": "10 Mac 2026, 7:00 mlm",  // KL 19:00
	} {
		if got := sesiTime("ms", in); got != want {
			t.Errorf("sesiTime(%q) = %q, want %q", in, got, want)
		}
	}
}
