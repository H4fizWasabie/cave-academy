package site

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"
)

// Ask!Jea sessions: one conversation of a user with a bot. The current session
// rule is currentSession (chat.go); this file has the "Sesi baharu" route and
// what the "Sesi lepas" list and the read-only past view need.

const (
	pastListMax = 20 // past sessions in the "Sesi lepas" list
	titleRunes  = 60 // first question shown in the list
)

// sesiRow is one entry of the "Sesi lepas" list.
type sesiRow struct {
	ID    int64
	When  string
	Title string
}

var malayMonths = [...]string{"Jan", "Feb", "Mac", "Apr", "Mei", "Jun", "Jul", "Ogo", "Sep", "Okt", "Nov", "Dis"}

// sesiTime formats a stored UTC timestamp in KL time: "9 Dis 2026, 8:40 mlm",
// or "9 Dec 2026, 8:40 pm" in English.
func sesiTime(lang, stored string) string {
	t, err := time.ParseInLocation(dbTime, stored, time.UTC)
	if err != nil {
		return stored
	}
	t = t.In(klZone)
	if lang == "en" {
		return t.Format("2 Jan 2006, 3:04 pm")
	}
	part := "pg"
	switch h := t.Hour(); {
	case h >= 19:
		part = "mlm"
	case h >= 12:
		part = "ptg"
	}
	return fmt.Sprintf("%d %s %d, %d:%02d %s", t.Day(), malayMonths[t.Month()-1], t.Year(), (t.Hour()+11)%12+1, t.Minute(), part)
}

// pastSessions lists the user's latest sessions with this bot that have
// messages, newest first, leaving out session cur (0 for none). Each is
// titled by its first question.
func (s *Server) pastSessions(lang string, u *User, bot Bot, cur int64) []sesiRow {
	rows, err := s.db.Query(`SELECT s.id, m.created_at, m.content FROM chat_sessions s
		JOIN chat_messages m ON m.id = (SELECT MIN(id) FROM chat_messages WHERE user_id = s.user_id AND bot = s.bot AND session_id = s.id AND role = 'user')
		WHERE s.user_id = ? AND s.bot = ? AND s.id != ? ORDER BY s.id DESC LIMIT ?`, u.ID, bot.Slug, cur, pastListMax)
	if err != nil {
		log.Printf("past sessions: %v", err)
		return nil
	}
	defer rows.Close()
	var out []sesiRow
	for rows.Next() {
		var r sesiRow
		var at, first string
		if rows.Scan(&r.ID, &at, &first) != nil {
			continue
		}
		r.When, r.Title = sesiTime(lang, at), first
		if q := []rune(first); len(q) > titleRunes {
			r.Title = string(q[:titleRunes]) + "…"
		}
		out = append(out, r)
	}
	return out
}

// sessionStart is the time of the first message of session sid, formatted, and
// whether the session is this user's, with this bot, and has messages.
func (s *Server) sessionStart(lang string, u *User, bot Bot, sid int64) (string, bool) {
	var at sql.NullString
	s.db.QueryRow(`SELECT MIN(created_at) FROM chat_messages WHERE user_id = ? AND bot = ? AND session_id = ?`, u.ID, bot.Slug, sid).Scan(&at)
	return sesiTime(lang, at.String), at.Valid
}

// sesiBaharu handles POST /ai-nlp-bots/{slug}/sesi-baharu: it opens a new
// session when the current one has messages (an empty one is already new), and
// goes back to the bot page. A plain form, so it works without JS.
func (s *Server) sesiBaharu(w http.ResponseWriter, r *http.Request) {
	if !sameOrigin(r) {
		http.Error(w, tr(r, "Permintaan ditolak", "Request rejected"), http.StatusForbidden)
		return
	}
	bot, ok := findBot(r.PathValue("slug"))
	if !ok {
		s.notFound(w, r)
		return
	}
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	if !s.canUseBot(u, bot.Slug) {
		http.Error(w, tr(r, "Bot ini memerlukan langganan", "This bot requires a subscription"), http.StatusForbidden)
		return
	}
	if sid := s.currentSession(u, bot); sid != 0 {
		_, err := s.db.Exec(`INSERT INTO chat_sessions (user_id, bot, created_at)
			SELECT ?, ?, ? WHERE EXISTS (SELECT 1 FROM chat_messages WHERE user_id = ? AND bot = ? AND session_id = ?)`,
			u.ID, bot.Slug, s.now().UTC().Format(dbTime), u.ID, bot.Slug, sid)
		if err != nil {
			log.Printf("new session: %v", err)
		}
	}
	http.Redirect(w, r, lp(r, "/ai-nlp-bots/"+bot.Slug), http.StatusSeeOther)
}
