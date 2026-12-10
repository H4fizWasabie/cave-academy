package site

import (
	"database/sql"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
)

func TestMigrateAddsFreeBotAndLeavesExistingUsersUnrestricted(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		t.Fatal(err)
	}
	// users as it was before free_bot.
	if _, err := old.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT NOT NULL UNIQUE, password_hash TEXT NOT NULL,
		plan TEXT NOT NULL DEFAULT 'free', created_at TEXT NOT NULL DEFAULT (datetime('now')), is_admin INTEGER NOT NULL DEFAULT 0);
		INSERT INTO users (name, email, password_hash) VALUES ('Lama', 'lama@example.com', 'x')`); err != nil {
		t.Fatal(err)
	}
	old.Close()
	for range 2 { // the second open must change nothing
		db, err := OpenDB(path)
		if err != nil {
			t.Fatal(err)
		}
		var free sql.NullString
		if err := db.QueryRow(`SELECT free_bot FROM users WHERE email = 'lama@example.com'`).Scan(&free); err != nil || free.Valid {
			t.Fatalf("free_bot = %v, err %v; want NULL", free, err)
		}
		db.Close()
	}
}

func TestSignupStoresTheChosenBotAndRefusesAMissingOrUnknownOne(t *testing.T) {
	s := newTestServer(t)
	for _, bot := range []string{"", "bukan-bot", "Hr"} {
		form := signupForm("ali@example.com")
		form.Set("bot", bot)
		rec := authPost(t, s, "/daftar", form, nil)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Sila pilih satu bot Ask!Jea.") || sessionOf(rec) != nil {
			t.Errorf("bot %q: code %d, session %v", bot, rec.Code, sessionOf(rec))
		}
		if !strings.Contains(rec.Body.String(), `value="ali@example.com"`) {
			t.Errorf("bot %q: email not kept", bot)
		}
	}
	var n int
	s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d users created without a valid bot", n)
	}
	signUpWith(t, s, "ali@example.com", "stres")
	var free string
	if err := s.db.QueryRow(`SELECT free_bot FROM users`).Scan(&free); err != nil || free != "stres" {
		t.Errorf("free_bot = %q, %v", free, err)
	}
}

func TestSignupFormOffersAllBotsAndPreselectsFromNext(t *testing.T) {
	s := newTestServer(t)
	_, body := get(t, s, "/daftar")
	for _, b := range bots {
		if !strings.Contains(body, `name="bot" value="`+b.Slug+`"`) || !strings.Contains(body, botAudience[b.Slug]) {
			t.Errorf("signup form lacks bot %s", b.Slug)
		}
	}
	if !strings.Contains(body, "Pilihan ini kekal. Bot lain boleh digunakan dengan langganan.") || strings.Contains(body, " checked") {
		t.Error("signup form: permanence note missing, or a bot is preselected without next")
	}
	_, body = get(t, s, "/daftar?next=/ai-nlp-bots/hr")
	if !strings.Contains(body, `value="hr" checked`) || strings.Count(body, " checked") != 1 {
		t.Error("next=/ai-nlp-bots/hr does not preselect hr alone")
	}
	_, body = get(t, s, "/daftar?next=/ai-nlp-bots/tiada")
	if strings.Contains(body, " checked") {
		t.Error("unknown bot in next preselected")
	}
}

func TestFreeUserIsLockedOutOfOtherBots(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")

	if code := g.send("educators", "Soalan", c).Code; code != http.StatusForbidden {
		t.Errorf("form post to a locked bot = %d, want 403", code)
	}
	code, out := g.sendJSON("educators", "Soalan", c)
	if msg, _ := out["error"].(string); code != http.StatusForbidden || !strings.Contains(msg, "langganan") || !strings.Contains(msg, "/pelan") || !strings.Contains(msg, "HR") {
		t.Errorf("JSON post to a locked bot = %d %q", code, msg)
	}
	if g.or.count() != 0 || g.rows(t, "1=1") != 0 {
		t.Error("a refused send reached the model or was stored")
	}

	// Own bot still works.
	if code, _ := g.sendJSON("hr", "Soalan", c); code != http.StatusOK {
		t.Errorf("own bot = %d, want 200", code)
	}

	// GET: locked block, no chat box, link to /pelan and back to the own bot.
	for _, path := range []string{"/ai-nlp-bots/educators", "/ai-nlp-bots/educators?sesi=1"} {
		rec := request(g.s, path, c)
		body := rec.Body.String()
		for _, want := range []string{"Bot ini memerlukan langganan", `href="/pelan"`, `href="/ai-nlp-bots/hr"`, "Ask!Jea HR &amp; People Management"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", path, want)
			}
		}
		if rec.Code != http.StatusOK || strings.Contains(body, "<textarea") || strings.Contains(body, "sesi-baharu") {
			t.Errorf("%s: code %d or chat form shown", path, rec.Code)
		}
	}

	// The stress bot's crisis numbers still show when it is locked.
	body := request(g.s, "/ai-nlp-bots/stres", c).Body.String()
	if !strings.Contains(body, "Befrienders KL 03-7627 2929") || strings.Contains(body, "<textarea") {
		t.Error("locked stres page: notice missing or chat shown")
	}

	// Bots list: own bot marked, the others point to /pelan.
	body = request(g.s, "/ai-nlp-bots", c).Body.String()
	if strings.Count(body, "Bot anda") != 1 || strings.Count(body, "Perlu langganan") != 3 {
		t.Errorf("bots list marks: Bot anda x%d, Perlu langganan x%d", strings.Count(body, "Bot anda"), strings.Count(body, "Perlu langganan"))
	}
}

func TestSubscriptionUnlocksEveryBotAndExpiryLocksAgain(t *testing.T) {
	g := newChatRig(t)
	rig := &bclRig{t: t, s: g.s, clock: g.clock}
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	pid := rig.plan("Pro", 2900, 20, 30, proLink)
	rig.subscribe("siti@example.com", pid, -1, 29, "A")
	for _, b := range bots {
		if code, _ := g.sendJSON(b.Slug, "Soalan", c); code != http.StatusOK {
			t.Errorf("subscribed user, %s = %d, want 200", b.Slug, code)
		}
	}
	if body := request(g.s, "/ai-nlp-bots/educators", c).Body.String(); !strings.Contains(body, "<textarea") || strings.Contains(body, "Bot ini memerlukan langganan") {
		t.Error("subscribed user sees a locked page")
	}
	if body := request(g.s, "/ai-nlp-bots", c).Body.String(); strings.Contains(body, "Perlu langganan") {
		t.Error("subscribed user sees locked marks")
	}

	g.clock = g.clock.AddDate(0, 0, 31) // subscription over: back to the chosen bot
	if code, _ := g.sendJSON("educators", "Soalan", c); code != http.StatusForbidden {
		t.Errorf("after expiry, other bot = %d, want 403", code)
	}
	if code, _ := g.sendJSON("hr", "Soalan", c); code != http.StatusOK {
		t.Errorf("after expiry, own bot = %d, want 200", code)
	}
}

func TestManualPaidOverrideUnlocksEveryBot(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	g.setPlan(t, "siti@example.com", "paid")
	if code, _ := g.sendJSON("educators", "Soalan", c); code != http.StatusOK {
		t.Errorf("paid override, other bot = %d, want 200", code)
	}
}

func TestUserWithoutFreeBotUsesEveryBot(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com") // free_bot NULL
	for _, b := range bots {
		if code, _ := g.sendJSON(b.Slug, "Soalan", c); code != http.StatusOK {
			t.Errorf("unrestricted user, %s = %d, want 200", b.Slug, code)
		}
	}
	if strings.Contains(request(g.s, "/ai-nlp-bots", c).Body.String(), "Perlu langganan") {
		t.Error("unrestricted user sees locked marks")
	}
}

func TestSesiBaharuOnALockedBotIsRefused(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	uid := g.userID(t, "siti@example.com")
	g.seed(t, uid, "educators", "2026-01-01 00:00:00", "Soalan", "Jawapan")
	before := g.sessions(t)
	rec := authPost(t, g.s, "/ai-nlp-bots/educators/sesi-baharu", url.Values{}, []*http.Cookie{c})
	if rec.Code != http.StatusForbidden || g.sessions(t) != before {
		t.Errorf("sesi-baharu on a locked bot = %d, sessions %d -> %d", rec.Code, before, g.sessions(t))
	}
}

// A crisis message still gets the help lines on a locked bot; nothing is
// stored there and the model is not called.
func TestCrisisMessageOnALockedBotGetsTheHelpLines(t *testing.T) {
	g := newChatRig(t)
	c := signUpWith(t, g.s, "aminah@example.com", "hr")
	code, out := g.sendJSON("stres", "Saya nak mati", c)
	if reply, _ := out["reply"].(string); code != http.StatusOK || reply != crisisReply {
		t.Errorf("crisis on a locked bot = %d %v", code, out)
	}
	if g.or.count() != 0 || g.rows(t, "1=1") != 0 {
		t.Error("crisis on a locked bot reached the model or was stored")
	}
}
