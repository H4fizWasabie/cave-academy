package site

import (
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"
)

// formView is the template data for a page with a form: the submitted values
// (kept on error), per-field error messages in the page language, and the thank-you flag.
type formView struct {
	V      map[string]string
	Err    map[string]string
	Thanks bool
}

// readForm parses a POSTed form (body capped at 64 KB) and returns the named
// fields trimmed. "website" is the honeypot field and is always included.
func readForm(w http.ResponseWriter, r *http.Request, names ...string) (map[string]string, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, tr(r, "Borang terlalu besar atau tidak sah.", "The form is too large or invalid."), http.StatusBadRequest)
		return nil, false
	}
	v := map[string]string{"website": strings.TrimSpace(r.PostFormValue("website"))}
	for _, n := range names {
		v[n] = strings.TrimSpace(r.PostFormValue(n))
	}
	return v, true
}

// isBot reports a submission to treat like a honeypot hit: the "website" trap
// is filled, or the hidden "ts" (unix seconds the form was rendered) is missing,
// unparseable, in the future or under 3 seconds old. Handlers then pretend success.
// ponytail: ts is unsigned, so a bot aimed at this site can forge it; upgrade = HMAC the timestamp.
func (s *Server) isBot(r *http.Request) bool {
	if r.PostFormValue("website") != "" {
		return true
	}
	ts, err := strconv.ParseInt(r.PostFormValue("ts"), 10, 64)
	return err != nil || s.now().Unix()-ts < 3 // also catches a ts in the future
}

func validEmail(s string) bool {
	a, err := mail.ParseAddress(s)
	return err == nil && a.Address == s && len(s) <= 254
}

// validPhone accepts digits with optional + ( ) - and spaces, 9 to 15 digits.
func validPhone(s string) bool {
	digits := 0
	for _, c := range s {
		switch {
		case c >= '0' && c <= '9':
			digits++
		case c == '+' || c == '-' || c == ' ' || c == '(' || c == ')':
		default:
			return false
		}
	}
	return digits >= 9 && digits <= 15
}

// require adds msg to errs[field] when the value is empty or longer than max runes.
func require(errs map[string]string, v map[string]string, field string, max int, msg string) {
	if x := v[field]; x == "" || utf8.RuneCountInString(x) > max {
		errs[field] = msg
	}
}

// notifyAdmin emails the submission to ADMIN_EMAIL, Reply-To the submitter. The row is already saved,
// so a mail failure is only logged.
func (s *Server) notifyAdmin(subject string, v map[string]string, fields [][2]string) {
	var b strings.Builder
	for _, f := range fields {
		fmt.Fprintf(&b, "%s: %s\n", f[1], v[f[0]])
	}
	if err := s.mailer.SendReplyTo(s.config.AdminEmail, v["email"], subject, b.String()); err != nil {
		log.Printf("mail %q: %v", subject, err)
	}
}

func (s *Server) hubungi(w http.ResponseWriter, r *http.Request) {
	page := Page{Title: tr(r, "Hubungi Kami", "Contact Us"),
		Description: tr(r, "Hubungi The Cave Academy melalui WhatsApp, e-mel atau borang untuk soalan tentang latihan, Ask!Jea dan produk digital.",
			"Contact The Cave Academy by WhatsApp, email or the form with questions about training, Ask!Jea and digital products."),
		Nav: "hubungi", Crumb: tr(r, "Hubungi Kami", "Contact Us"), CSS: []string{"pages"}}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		page.Data = formView{Thanks: r.URL.Query().Get("terima-kasih") == "1"}
		s.render(w, "hubungi", page)
	case http.MethodPost:
		if !s.formAllowed(w, r) {
			return
		}
		fields := [][2]string{{"name", "Nama"}, {"email", "E-mel"}, {"message", "Mesej"}}
		v, ok := readForm(w, r, "name", "email", "message")
		if !ok {
			return
		}
		if !s.isBot(r) {
			errs := map[string]string{}
			require(errs, v, "name", 100, tr(r, "Sila masukkan nama anda.", "Please enter your name."))
			if !validEmail(v["email"]) {
				errs["email"] = tr(r, "Sila masukkan alamat e-mel yang sah.", "Please enter a valid email address.")
			}
			require(errs, v, "message", 2000, tr(r, "Sila tulis mesej anda.", "Please write your message."))
			if len(errs) > 0 {
				page.Data = formView{V: v, Err: errs}
				s.renderStatus(w, http.StatusUnprocessableEntity, "hubungi", page)
				return
			}
			if _, err := s.db.Exec("INSERT INTO contact_messages (name, email, message) VALUES (?, ?, ?)", v["name"], v["email"], v["message"]); err != nil {
				log.Printf("save contact message: %v", err)
				http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
				return
			}
			s.formSaved(r)
			s.notifyAdmin("Mesej baharu dari borang Hubungi Kami", v, fields)
		}
		http.Redirect(w, r, lp(r, "/hubungi-kami?terima-kasih=1"), http.StatusSeeOther)
	default:
		http.Error(w, tr(r, "Kaedah tidak dibenarkan", "Method not allowed"), http.StatusMethodNotAllowed)
	}
}
