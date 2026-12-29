package site

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io"
	"log"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	_ "time/tzdata" // Asia/Kuala_Lumpur must load on minimal servers too
)

const (
	freeDaily    = 5 // questions per KL day on the free plan
	planPaid     = "paid"
	maxMsgRunes  = 1000           // longest question
	historyTurns = 12             // stored turns of the current session sent to the model (6 question-and-answer pairs)
	sessionIdle  = 24 * time.Hour // silence after which the next question opens a new session
	pageMessages = 50             // stored turns shown on the page
	maxTokens    = 2000
	orTimeout    = 30 * time.Second
	orEndpoint   = "https://openrouter.ai/api/v1/chat/completions"
	dbTime       = "2006-01-02 15:04:05"
	waURL        = "https://wa.me/60123947200"
	defaultCap   = 2000 // OpenRouter-backed answers per KL day, all users (Config.ChatDailyCap)
)

// chatOpts holds what tests replace. The zero value is production.
type chatOpts struct {
	URL  string           // OpenRouter endpoint; "" = orEndpoint
	Now  func() time.Time // clock; nil = time.Now
	busy sync.Map         // user ids with a question in flight
}

func (s *Server) now() time.Time {
	if s.chat.Now != nil {
		return s.chat.Now()
	}
	return time.Now()
}

var klZone = func() *time.Location {
	if l, err := time.LoadLocation("Asia/Kuala_Lumpur"); err == nil {
		return l
	}
	return time.FixedZone("MYT", 8*3600) // no DST in Malaysia
}()

// chatMsg is one stored turn, ready to render: Role is "user" or "assistant".
type chatMsg struct {
	Role string
	Body template.HTML
}

// chatResult is the outcome of one send. Err is a user-facing message (in the
// request's language) with the HTTP status to answer with; Remaining is -1 on the paid plan.
type chatResult struct {
	Reply     string
	Err       string
	Status    int
	Remaining int
}

var errUpstream = errors.New("openrouter")

// monthStart is 00:00 KL on the 1st of the month t falls in (KL time), as a UTC dbTime string.
func monthStart(t time.Time) string {
	k := t.In(klZone)
	return time.Date(k.Year(), k.Month(), 1, 0, 0, 0, 0, klZone).UTC().Format(dbTime)
}

// dayStart is 00:00 KL on the day t falls in (KL time), as a UTC dbTime string.
func dayStart(t time.Time) string {
	k := t.In(klZone)
	return time.Date(k.Year(), k.Month(), k.Day(), 0, 0, 0, 0, klZone).UTC().Format(dbTime)
}

// remaining is the questions the user has left in their period (the KL day on
// the free plan, the KL month on a subscription), -1 when unlimited.
func (s *Server) remaining(u *User) int {
	e := s.entitlementOf(u) // plans.go: free freeDaily a day, a tier's monthly number, or -1 for unlimited
	if e.Limit < 0 {
		return -1
	}
	start := dayStart(s.now())
	if e.Monthly {
		start = monthStart(s.now())
	}
	n := 0
	s.db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE user_id = ? AND role = 'user' AND created_at >= ?`, u.ID, start).Scan(&n)
	return max(0, e.Limit-n)
}

// chatCap is the most answers the site buys from OpenRouter per KL day.
func (s *Server) chatCap() int {
	if s.config.ChatDailyCap > 0 {
		return s.config.ChatDailyCap
	}
	return defaultCap
}

// chatCapReached reports whether today's answers, free and paid users alike,
// have used up the cost guard. Counted from the stored questions, so it
// survives restarts.
func (s *Server) chatCapReached() bool {
	n0 := s.now().In(klZone)
	start := time.Date(n0.Year(), n0.Month(), n0.Day(), 0, 0, 0, 0, klZone).UTC().Format(dbTime)
	n := 0
	s.db.QueryRow(`SELECT COUNT(*) FROM chat_messages WHERE role = 'user' AND created_at >= ?`, start).Scan(&n)
	return n >= s.chatCap()
}

// currentSession is the id of the user's latest session with this bot if it
// is empty or its last message is under sessionIdle old, else 0: the next
// question then opens a new session.
func (s *Server) currentSession(u *User, bot Bot) int64 {
	var id int64
	var last sql.NullString
	err := s.db.QueryRow(`SELECT id, (SELECT created_at FROM chat_messages WHERE user_id = ? AND bot = ? AND session_id = chat_sessions.id ORDER BY id DESC LIMIT 1)
		FROM chat_sessions WHERE user_id = ? AND bot = ? ORDER BY id DESC LIMIT 1`, u.ID, bot.Slug, u.ID, bot.Slug).Scan(&id, &last)
	if err != nil {
		return 0
	}
	if t, err := time.ParseInLocation(dbTime, last.String, time.UTC); last.Valid && (err != nil || s.now().Sub(t) >= sessionIdle) {
		return 0
	}
	return id
}

// chatHistory returns the last n stored turns of one session, oldest first.
func (s *Server) chatHistory(u *User, bot Bot, sid int64, n int) []orMessage {
	rows, err := s.db.Query(`SELECT role, content FROM (SELECT id, role, content FROM chat_messages
		WHERE user_id = ? AND bot = ? AND session_id = ? ORDER BY id DESC LIMIT ?) ORDER BY id`, u.ID, bot.Slug, sid, n)
	if err != nil {
		log.Printf("chat history: %v", err)
		return nil
	}
	defer rows.Close()
	var out []orMessage
	for rows.Next() {
		var m orMessage
		if rows.Scan(&m.Role, &m.Content) == nil {
			out = append(out, m)
		}
	}
	return out
}

// pageHistory is chatHistory rendered for the template.
func (s *Server) pageHistory(u *User, bot Bot, sid int64) []chatMsg {
	var out []chatMsg
	for _, m := range s.chatHistory(u, bot, sid, pageMessages) {
		body := m.Content
		if m.Role == "assistant" { // replies stored before noDash existed
			body = noDash(body)
		}
		out = append(out, chatMsg{Role: m.Role, Body: formatBody(body)})
	}
	return out
}

// chatSend validates the question, enforces the question limit, asks the model
// and stores the exchange. Nothing is stored unless the model answered, so a
// failed call never costs the user a question.
func (s *Server) chatSend(r *http.Request, u *User, bot Bot, msg string) chatResult {
	res := func(status int, e string) chatResult {
		return chatResult{Err: e, Status: status, Remaining: s.remaining(u)}
	}
	switch n := utf8.RuneCountInString(msg); {
	case n == 0:
		return res(http.StatusBadRequest, tr(r, "Sila taip soalan anda.", "Please type your question."))
	case n > maxMsgRunes:
		return res(http.StatusBadRequest, fmt.Sprintf(tr(r, "Soalan terlalu panjang (maksimum %d aksara).", "Your question is too long (maximum %d characters)."), maxMsgRunes))
	}
	allowed := s.canUseBot(u, bot.Slug)
	// A flagged message gets the fixed help-line reply, whatever the key, limit,
	// cap or bot lock say, and the model is never called. It is stored (and counts
	// as one question) so the no-JS redirect shows it; a failed store still returns
	// it. On a locked bot nothing is stored: the user has no session there.
	// The check ignores the page's language; only the reply follows it.
	if kind, _ := classifyCrisis(msg, true); kind != crisisNone {
		reply := crisisFor(r, kind)
		if !allowed {
			return chatResult{Reply: reply, Remaining: s.remaining(u)}
		}
		if err := s.storeExchange(u, bot, s.currentSession(u, bot), msg, reply); err != nil {
			log.Printf("chat store: %v", err)
		}
		return chatResult{Reply: reply, Remaining: s.remaining(u)}
	}
	if !allowed { // before anything is stored or sent to the model
		return res(http.StatusForbidden, lockedMsg(r, u, s.baseURL()))
	}
	if s.config.OpenRouterKey == "" {
		return res(http.StatusServiceUnavailable, tr(r, "Maaf, chatbot belum disediakan. Sila cuba lagi kemudian atau hubungi kami di WhatsApp: ",
			"Sorry, the chatbot has not been set up yet. Please try again later or contact us on WhatsApp: ")+waURL)
	}
	// One question at a time per user, so parallel requests cannot slip past the limit.
	if _, busy := s.chat.busy.LoadOrStore(u.ID, true); busy {
		return res(http.StatusTooManyRequests, tr(r, "Sila tunggu jawapan kepada soalan sebelumnya.", "Please wait for the answer to your previous question."))
	}
	defer s.chat.busy.Delete(u.ID)
	if s.remaining(u) == 0 {
		e := s.entitlementOf(u)
		if e.Monthly {
			return res(http.StatusTooManyRequests, fmt.Sprintf(tr(r,
				"Anda sudah menggunakan had soalan bulan ini (%d soalan sebulan). Anda boleh bertanya lagi pada 1 hari bulan depan, atau lihat pelan langganan di %s atau hubungi kami di WhatsApp: %s",
				"You have used this month's question limit (%d questions a month). New questions open on the 1st of next month, or see the subscription plans at %s or contact us on WhatsApp: %s"),
				e.Limit, s.baseURL()+lp(r, "/pelan"), waURL))
		}
		return res(http.StatusTooManyRequests, fmt.Sprintf(tr(r,
			"Anda sudah menggunakan had soalan hari ini (%d soalan sehari). Cuba lagi esok, atau lihat pelan langganan di %s atau hubungi kami di WhatsApp: %s",
			"You have used today's question limit (%d questions a day). Try again tomorrow, or see the subscription plans at %s or contact us on WhatsApp: %s"),
			e.Limit, s.baseURL()+lp(r, "/pelan"), waURL))
	}

	if s.chatCapReached() {
		log.Printf("chat: daily cap of %d reached, not calling OpenRouter", s.chatCap())
		return res(http.StatusServiceUnavailable, tr(r, "Chatbot sedang sibuk. Sila cuba lagi kemudian. Soalan ini tidak ditolak daripada baki soalan anda.",
			"The chatbot is busy right now. Please try again later. Your question has not been counted against your remaining questions."))
	}

	// The knowledge search also reads the session's previous question, so a
	// follow-up whose own words match nothing still finds its reference text.
	sid := s.currentSession(u, bot)
	var prev string
	s.db.QueryRow(`SELECT content FROM chat_messages WHERE user_id = ? AND bot = ? AND session_id = ? AND role = 'user' ORDER BY id DESC LIMIT 1`,
		u.ID, bot.Slug, sid).Scan(&prev)
	sys := s.systemMessage(r, u, bot, msg, prev)
	turns := append([]orMessage{{"system", sys}}, s.chatHistory(u, bot, sid, historyTurns)...)
	turns = append(turns, orMessage{"user", msg})
	reply, err := s.askModel(bot.Slug, turns)
	if err != nil {
		log.Printf("chat: %v", err) // never includes the key
		return res(http.StatusBadGateway, tr(r, "Maaf, bot tidak dapat menjawab sekarang. Soalan ini tidak ditolak daripada baki soalan anda. Sila cuba semula sebentar lagi.",
			"Sorry, the bot cannot answer right now. Your question has not been counted against your remaining questions. Please try again shortly."))
	}
	if err := s.storeExchange(u, bot, sid, msg, reply); err != nil {
		log.Printf("chat store: %v", err)
		return res(http.StatusInternalServerError, tr(r, "Maaf, berlaku ralat dalaman. Sila cuba lagi.", "Sorry, something went wrong on our side. Please try again."))
	}
	return chatResult{Reply: reply, Remaining: s.remaining(u)}
}

// systemMessage is the system message for one question: the bot's prompt, its
// reference text, on the English site the line that tells the model the visitor
// reads English (the prompts themselves stay Malay-first). prev is the session's
// previous question.
func (s *Server) systemMessage(r *http.Request, u *User, bot Bot, msg, prev string) string {
	sys := systemPrompt(bot, u.Name) + s.coreContext(bot) + s.knowledgeContext(bot, msg+" "+prev)
	if langOf(r) == "en" {
		sys += englishSiteNote
	}
	return sys
}

// storeExchange stores one question and its answer in session sid, opening a
// new session first when sid is 0.
func (s *Server) storeExchange(u *User, bot Bot, sid int64, msg, reply string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	at := s.now().UTC().Format(dbTime)
	if sid == 0 {
		r, err := tx.Exec(`INSERT INTO chat_sessions (user_id, bot, created_at) VALUES (?, ?, ?)`, u.ID, bot.Slug, at)
		if err != nil {
			return err
		}
		if sid, err = r.LastInsertId(); err != nil {
			return err
		}
	}
	for _, m := range [][2]string{{"user", msg}, {"assistant", reply}} {
		if _, err := tx.Exec(`INSERT INTO chat_messages (user_id, bot, session_id, role, content, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			u.ID, bot.Slug, sid, m[0], m[1], at); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// orMessage is one chat completion message.
type orMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var orClient = &http.Client{Timeout: orTimeout}

// askModel makes one non-streaming OpenRouter chat completion and returns the
// assistant's text. bot is only for the prompt-size log line.
func (s *Server) askModel(bot string, messages []orMessage) (string, error) {
	// Reasoning off: reasoning tokens count against max_tokens and can leave no room for the answer.
	payload := map[string]any{"model": s.config.OpenRouterModel, "messages": messages, "max_tokens": maxTokens, "reasoning": map[string]any{"enabled": false}}
	if hosts := s.config.OpenRouterHosts; len(hosts) > 0 {
		payload["provider"] = map[string]any{"order": hosts, "allow_fallbacks": false}
	}
	body, _ := json.Marshal(payload)
	url := s.chat.URL
	if url == "" {
		url = orEndpoint
	}
	ctx, cancel := context.WithTimeout(context.Background(), orTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+s.config.OpenRouterKey)
	req.Header.Set("HTTP-Referer", "https://thecaveacademy.com")
	req.Header.Set("X-Title", "The Cave Academy")
	resp, err := orClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: request failed", errUpstream) // not err: its text must stay free of the URL/key
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("%w: status %d: %.200s", errUpstream, resp.StatusCode, raw)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Usage struct {
			PromptTokens int `json:"prompt_tokens"`
		} `json:"usage"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || len(out.Choices) == 0 {
		return "", fmt.Errorf("%w: unreadable answer: %.200s", errUpstream, raw)
	}
	log.Printf("chat: bot=%s prompt_tokens=%d", bot, out.Usage.PromptTokens) // sizes only, never message text
	reply := strings.TrimSpace(out.Choices[0].Message.Content)
	if reply == "" {
		return "", fmt.Errorf("%w: empty answer", errUpstream)
	}
	return noDash(reply), nil
}

// chatPost handles POST /ai-nlp-bots/{slug}. A form post (no JS) is answered
// with a redirect back to the page, or the page again with the error and the
// draft; chat.js asks for JSON with Accept: application/json.
func (s *Server) chatPost(w http.ResponseWriter, r *http.Request, bot Bot) {
	if !sameOrigin(r) {
		http.Error(w, tr(r, "Permintaan ditolak", "Request rejected"), http.StatusForbidden)
		return
	}
	wantJSON := strings.Contains(r.Header.Get("Accept"), "application/json")
	u := s.currentUser(r)
	if u == nil {
		if wantJSON {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": tr(r, "Sila log masuk untuk bertanya.", "Please log in to ask a question."), "login": lp(r, "/log-masuk") + "?next=" + lp(r, r.URL.Path)})
			return
		}
		s.requireUser(w, r)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if r.ParseForm() != nil {
		http.Error(w, tr(r, "Permintaan ditolak", "Request rejected"), http.StatusBadRequest)
		return
	}
	msg := strings.TrimSpace(r.PostFormValue("message"))
	var res chatResult
	if ip := clientIP(r); s.abuse.chatIP.over(ip) {
		log.Printf("chat: per-IP limit hit, ip=%s", ip)
		res = chatResult{Err: tooMany(r), Status: http.StatusTooManyRequests, Remaining: s.remaining(u)}
	} else {
		s.abuse.chatIP.add(ip)
		res = s.chatSend(r, u, bot, msg)
	}
	switch {
	case wantJSON && res.Err != "":
		writeJSON(w, res.Status, map[string]any{"error": res.Err, "remaining": res.Remaining})
	case wantJSON:
		writeJSON(w, http.StatusOK, map[string]any{"reply": res.Reply, "remaining": res.Remaining})
	case res.Err != "":
		s.renderBot(w, r, res.Status, bot, u, res.Err, msg, 0)
	default:
		http.Redirect(w, r, lp(r, r.URL.Path)+"#terkini", http.StatusSeeOther)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// Reply text is shown escaped, with its line breaks kept (CSS white-space:
// pre-wrap), **bold** (which may hold *italic*), *italic* and bare http(s)
// links. An italic needs a non-space after the opening * and before the
// closing one, so "* item" bullets and "2 * 3" stay plain. chat.js does the
// same in the browser with textContent, so keep the regexps in step.
var (
	inlineRe = regexp.MustCompile(`\*\*(?:[^*\n]|\*[^*\s][^*\n]*\*)+\*\*|\*[^*\s](?:[^*\n]*[^*\s])?\*|https?://[^\s<>"'*]+`)
	emRe     = regexp.MustCompile(`\*([^*\n]+)\*`)
)

// The client does not want em dashes in PICO's replies; the prompt asks for
// none and noDash removes any that slip through: a dash between numbers
// becomes a hyphen, a dash opening a line goes, any other em or en dash
// becomes a comma.
var (
	dashRangeRe  = regexp.MustCompile(`(\d)[ \t]*[–—][ \t]*(\d)`)
	dashLeadRe   = regexp.MustCompile(`(?m)^[ \t]*[–—][ \t]*`)
	dashRe       = regexp.MustCompile(`[ \t]*[–—][ \t]*`)
	commaPunctRe = regexp.MustCompile(`,\s*([.,!?:;])`)
)

func noDash(s string) string {
	if !strings.ContainsAny(s, "–—") {
		return s
	}
	s = dashRangeRe.ReplaceAllString(s, "$1-$2")
	s = dashLeadRe.ReplaceAllString(s, "")
	s = dashRe.ReplaceAllString(s, ", ")
	return commaPunctRe.ReplaceAllString(s, "$1")
}

func formatBody(text string) template.HTML {
	var b strings.Builder
	last := 0
	for _, m := range inlineRe.FindAllStringIndex(text, -1) {
		b.WriteString(html.EscapeString(text[last:m[0]]))
		tok := text[m[0]:m[1]]
		last = m[1]
		if strings.HasPrefix(tok, "**") {
			// Escaping leaves * alone, so italics are matched after it.
			b.WriteString("<strong>" + emRe.ReplaceAllString(html.EscapeString(tok[2:len(tok)-2]), "<em>$1</em>") + "</strong>")
			continue
		}
		if tok[0] == '*' {
			b.WriteString("<em>" + html.EscapeString(tok[1:len(tok)-1]) + "</em>")
			continue
		}
		link := strings.TrimRight(tok, ".,;:!?)]")
		last = m[0] + len(link) // punctuation after the link is plain text
		b.WriteString(`<a href="` + html.EscapeString(link) + `" target="_blank" rel="noopener noreferrer nofollow">` + html.EscapeString(link) + `</a>`)
	}
	b.WriteString(html.EscapeString(text[last:]))
	return template.HTML(b.String())
}
