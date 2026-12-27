package site

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

const (
	sessionCookie = "session"
	sessionTTL    = 30 * 24 * time.Hour
	defaultNext   = "/ai-nlp-bots"
	minPassword   = 8
	maxPassword   = 72 // bcrypt ignores (or rejects) anything longer
)

// User is the logged-in account. Plan is "free" or "paid".
type User struct {
	ID      int64
	Name    string
	Email   string
	Plan    string
	IsAdmin bool   // set only by the make-admin CLI; see admin.go
	FreeBot string // slug of the bot a free account may use; "" = unrestricted (see canUseBot)
}

// FirstName is the first word of the name, for the header.
func (u *User) FirstName() string {
	f, _, _ := strings.Cut(u.Name, " ")
	return f
}

// currentUser returns the user behind the request's session cookie, or nil
// when logged out, the token is unknown, or the session has expired.
func (s *Server) currentUser(r *http.Request) *User {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil
	}
	u := &User{}
	var free sql.NullString
	err = s.db.QueryRow(`SELECT u.id, u.name, u.email, u.plan, u.is_admin, u.free_bot FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token = ? AND s.expires_at > datetime('now')`, c.Value).Scan(&u.ID, &u.Name, &u.Email, &u.Plan, &u.IsAdmin, &free)
	if err != nil {
		return nil
	}
	u.FreeBot = free.String
	return u
}

// requireUser returns the logged-in user. When logged out it redirects to
// /log-masuk?next=<this page> and returns false: the handler must just return.
func (s *Server) requireUser(w http.ResponseWriter, r *http.Request) (*User, bool) {
	if u := s.currentUser(r); u != nil {
		return u, true
	}
	http.Redirect(w, r, lp(r, "/log-masuk")+"?next="+url.QueryEscape(lp(r, r.URL.RequestURI())), http.StatusSeeOther)
	return nil, false
}

// reqWriter remembers the request so render can fill Page.User without every
// handler passing it in. ServeHTTP wraps each response writer in one.
type reqWriter struct {
	http.ResponseWriter
	r *http.Request
}

func (w *reqWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// authData is Page.Data for the auth.html template.
type authData struct {
	Mode  string // "daftar", "masuk" or "keluar"
	Name  string
	Email string
	Next  string // only a safe, explicit next; "" when none was given
	Error string
	Bot   string     // the chosen (or, from next, preselected) bot slug on /daftar
	Bots  []homeRoom // the bot picker on /daftar, filled by authPage
}

// safeNext returns next when it is a local path ("/x", not "//x" or "/\x"),
// else "". This is what stops open redirects.
func safeNext(next string) string {
	u, err := url.Parse(next)
	if err != nil || u.Scheme != "" || u.Host != "" || !strings.HasPrefix(next, "/") ||
		strings.HasPrefix(next, "//") || strings.Contains(next, "\\") {
		return ""
	}
	return next
}

// sameOrigin is the CSRF check on top of SameSite=Lax: a POST that carries an
// Origin header must come from this host.
func sameOrigin(r *http.Request) bool {
	o := r.Header.Get("Origin")
	if o == "" {
		return true
	}
	u, err := url.Parse(o)
	return err == nil && u.Host == r.Host
}

// authForm handles the shared plumbing of the three auth endpoints: method
// check, CSRF, form parsing. It returns false when it has already responded.
func authForm(w http.ResponseWriter, r *http.Request) bool {
	if r.Method != http.MethodPost {
		http.Error(w, tr(r, "Kaedah tidak dibenarkan", "Method not allowed"), http.StatusMethodNotAllowed)
		return false
	}
	if !sameOrigin(r) || r.ParseForm() != nil {
		http.Error(w, tr(r, "Permintaan ditolak", "Request rejected"), http.StatusForbidden)
		return false
	}
	return true
}

// passwordShort and passwordLong are the password length errors (sign up and reset).
func passwordShort(r *http.Request) string {
	return tr(r, "Kata laluan mestilah sekurang-kurangnya 8 aksara.", "Your password must be at least 8 characters.")
}

func passwordLong(r *http.Request) string {
	return tr(r, "Kata laluan terlalu panjang (maksimum 72 aksara).", "Your password is too long (maximum 72 characters).")
}

func isGet(r *http.Request) bool { return r.Method == http.MethodGet || r.Method == http.MethodHead }

func (s *Server) authPage(w http.ResponseWriter, r *http.Request, status int, title string, d authData) {
	if d.Mode == "daftar" {
		for i, b := range bots {
			d.Bots = append(d.Bots, homeRoom{Bot: b, No: i + 1, Audience: audienceOf(r, b.Slug)})
		}
	}
	s.renderStatus(w, status, "auth", Page{Title: title, Crumb: title, Data: d})
}

// botFromNext is the bot slug when next is a bot page ("/ai-nlp-bots/hr", or the same under /en), else "".
func botFromNext(next string) string {
	u, err := url.Parse(next)
	if err != nil {
		return ""
	}
	slug, _ := strings.CutPrefix(stripEN(u.Path), "/ai-nlp-bots/")
	if _, ok := findBot(slug); ok {
		return slug
	}
	return ""
}

func (s *Server) daftar(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.FormValue("next"))
	if isGet(r) {
		if s.currentUser(r) != nil {
			http.Redirect(w, r, orDefault(r, next), http.StatusSeeOther)
			return
		}
		s.authPage(w, r, http.StatusOK, tr(r, "Daftar", "Sign Up"), authData{Mode: "daftar", Next: next, Bot: botFromNext(next)})
		return
	}
	if !authForm(w, r) {
		return
	}
	ip := clientIP(r)
	if s.limits.signupIP.over(ip) {
		s.authPage(w, r, http.StatusTooManyRequests, tr(r, "Daftar", "Sign Up"), authData{Mode: "daftar", Name: strings.TrimSpace(r.PostFormValue("name")),
			Email: normalizeEmail(r.PostFormValue("email")), Next: next, Bot: r.PostFormValue("bot"), Error: tooMany(r)})
		return
	}
	name := strings.TrimSpace(r.PostFormValue("name"))
	email := normalizeEmail(r.PostFormValue("email"))
	password := r.PostFormValue("password")
	bot := r.PostFormValue("bot")
	d := authData{Mode: "daftar", Name: name, Email: email, Next: next, Bot: bot}
	_, botOK := findBot(bot)
	switch {
	case name == "":
		d.Error = tr(r, "Sila masukkan nama anda.", "Please enter your name.")
	case !validEmail(email):
		d.Error = tr(r, "Sila masukkan e-mel yang sah.", "Please enter a valid email address.")
	case len(password) < minPassword:
		d.Error = passwordShort(r)
	case len(password) > maxPassword:
		d.Error = passwordLong(r)
	case !botOK:
		d.Error = tr(r, "Sila pilih satu bot Ask!Jea.", "Please choose one Ask!Jea bot.")
	}
	if d.Error != "" {
		s.authPage(w, r, http.StatusUnprocessableEntity, tr(r, "Daftar", "Sign Up"), d)
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
		return
	}
	res, err := s.db.Exec(`INSERT INTO users (name, email, password_hash, free_bot) VALUES (?, ?, ?, ?)`, name, email, string(hash), bot)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			d.Error = tr(r, "E-mel ini sudah berdaftar. Sila log masuk.", "This email is already registered. Please log in.")
			s.authPage(w, r, http.StatusUnprocessableEntity, tr(r, "Daftar", "Sign Up"), d)
			return
		}
		http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
		return
	}
	s.limits.signupIP.add(ip)
	id, _ := res.LastInsertId()
	if next == "" {
		next = lp(r, "/folder-saya?baharu=1") // a new account lands on its folder (folder.go)
	}
	s.startSession(w, r, id, next)
}

func (s *Server) logMasuk(w http.ResponseWriter, r *http.Request) {
	next := safeNext(r.FormValue("next"))
	if isGet(r) {
		if s.currentUser(r) != nil {
			http.Redirect(w, r, orDefault(r, next), http.StatusSeeOther)
			return
		}
		s.authPage(w, r, http.StatusOK, tr(r, "Log Masuk", "Log In"), authData{Mode: "masuk", Next: next})
		return
	}
	if !authForm(w, r) {
		return
	}
	email := normalizeEmail(r.PostFormValue("email"))
	ip := clientIP(r)
	if s.limits.loginEmail.over(email) || s.limits.loginIP.over(ip) { // refuse before touching the password
		s.authPage(w, r, http.StatusTooManyRequests, tr(r, "Log Masuk", "Log In"),
			authData{Mode: "masuk", Email: email, Next: next, Error: tooMany(r)})
		return
	}
	var id int64
	var hash string
	err := s.db.QueryRow(`SELECT id, password_hash FROM users WHERE email = ?`, email).Scan(&id, &hash)
	if err == nil {
		err = bcrypt.CompareHashAndPassword([]byte(hash), []byte(r.PostFormValue("password")))
	} else if err != sql.ErrNoRows {
		http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
		return
	}
	if err != nil {
		if validEmail(email) { // never keep attacker-sized keys in the limiter
			s.limits.loginEmail.add(email)
		}
		s.limits.loginIP.add(ip)
		s.authPage(w, r, http.StatusUnauthorized, tr(r, "Log Masuk", "Log In"),
			authData{Mode: "masuk", Email: email, Next: next, Error: tr(r, "E-mel atau kata laluan tidak betul.", "Incorrect email or password.")})
		return
	}
	s.limits.loginEmail.reset(email)
	s.startSession(w, r, id, next)
}

// logKeluar: GET shows a confirm button, POST ends the session. Logging out
// needs a POST so another site cannot do it with an image tag.
func (s *Server) logKeluar(w http.ResponseWriter, r *http.Request) {
	if isGet(r) {
		s.authPage(w, r, http.StatusOK, tr(r, "Log Keluar", "Log Out"), authData{Mode: "keluar"})
		return
	}
	if !authForm(w, r) {
		return
	}
	if c, err := r.Cookie(sessionCookie); err == nil {
		s.db.Exec(`DELETE FROM sessions WHERE token = ?`, c.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Path: "/", MaxAge: -1, HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r)})
	http.Redirect(w, r, lp(r, "/"), http.StatusSeeOther)
}

// startSession stores a new session for the user, sets the cookie and
// redirects to next (or the default landing page).
func (s *Server) startSession(w http.ResponseWriter, r *http.Request, userID int64, next string) {
	b := make([]byte, 32)
	rand.Read(b)
	token := hex.EncodeToString(b)
	s.db.Exec(`DELETE FROM sessions WHERE expires_at <= datetime('now')`) // housekeeping
	exp := time.Now().UTC().Add(sessionTTL).Format("2006-01-02 15:04:05")
	if _, err := s.db.Exec(`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`, token, userID, exp); err != nil {
		http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: token, Path: "/", MaxAge: int(sessionTTL.Seconds()),
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: isHTTPS(r)})
	http.Redirect(w, r, orDefault(r, next), http.StatusSeeOther)
}

func isHTTPS(r *http.Request) bool {
	// X-Forwarded-Proto is only believed from the reverse proxy on this box, like X-Forwarded-For in clientIP.
	return r.TLS != nil || (fromLoopback(r) && r.Header.Get("X-Forwarded-Proto") == "https")
}

func orDefault(r *http.Request, next string) string {
	if next == "" {
		return lp(r, defaultNext)
	}
	return next
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }
