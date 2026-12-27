package site

import (
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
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
		`Request a Quotation`, `Try Ask!Jea for Free`, `Scroll down`, `Empower Minds. Shape Leaders.`, `Together with <strong>The Cave Consult (TCC)</strong> team`,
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
	if rec := authPost(t, s, "/en/daftar", signupForm("b@example.com"), nil); rec.Header().Get("Location") != "/en/folder-saya?baharu=1" {
		t.Errorf("signup default = %q, want /en/folder-saya?baharu=1", rec.Header().Get("Location"))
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

// part2Pages are the marketing and trainer pages that are English under /en.
var part2Pages = []string{"/corporate-training", "/produk-digital", "/tentang-kami", "/hubungi-kami", "/trainer-panel", "/trainer"}

// malayMarkers must not appear in an English body; englishMarkers not in a Malay one.
var (
	malayMarkers   = []string{"Hubungi Kami", "Daftar", "Sila", " anda ", "Log Masuk", "Utama", "Hantar", "Wajib", "Terima kasih", "Mohon", "Maklumat", "Tentang", "Produk Digital", "Pilih"}
	englishMarkers = []string{"Contact Us", "Sign Up", "Log In", "Request a Quote", "Skip to main content", "Privacy Policy", "About Us", "Digital Products", "Send Message", "Required", "Thank you", "Submit Application"}
)

// liveTrainer creates a published Cave Trainer profile and returns its slug and the owner's cookie.
func liveTrainer(t *testing.T, s *Server) (string, *http.Cookie) {
	t.Helper()
	c := signUp(t, s, "lang-trainer@example.com")
	form := tpForm("display_name", "Ahmad Test", "headline", "Leadership coach", "bio", "Twenty years in the field.", "expertise", "leadership, sales", "years", "1")
	if code := tpSave(t, s, c, form); code != http.StatusSeeOther {
		t.Fatalf("create profile = %d", code)
	}
	slug := tpSlug(t, s, "lang-trainer@example.com")
	tpSet(t, s, slug, statusCaveTrainer, true)
	return slug, c
}

func TestPart2PagesHaveNoLeftoverMalay(t *testing.T) {
	s := newTestServer(t)
	slug, c := liveTrainer(t, s)
	pages := append([]string{}, part2Pages...)
	pages = append(pages, "/trainer/"+slug, "/trainer/profil")
	for _, p := range pages {
		code, ms := get2(s, p, c)
		if code != http.StatusOK {
			t.Fatalf("GET %s = %d", p, code)
		}
		code, en := get2(s, enPath(p), c)
		if code != http.StatusOK {
			t.Fatalf("GET %s = %d", enPath(p), code)
		}
		if !strings.Contains(en, `<html lang="en"`) {
			t.Errorf("%s is not lang=en", enPath(p))
		}
		for _, bad := range malayMarkers {
			if strings.Contains(en, bad) {
				t.Errorf("%s still has Malay %q", enPath(p), bad)
			}
		}
		for _, bad := range englishMarkers {
			if strings.Contains(ms, bad) {
				t.Errorf("%s has English %q", p, bad)
			}
		}
	}
	// A preview of an unpublished profile and the error states are English too.
	tpSet(t, s, slug, statusMember, false)
	_, en := get2(s, enPath("/trainer/"+slug), c)
	if !strings.Contains(en, "Preview: this profile has not been published") || strings.Contains(en, "Pratonton") {
		t.Error("English profile preview notice missing")
	}
}

func TestPart2EnglishLinksStayUnderEN(t *testing.T) {
	s := newTestServer(t)
	slug, c := liveTrainer(t, s)
	for _, p := range append(append([]string{}, part2Pages...), "/trainer/"+slug, "/trainer/profil") {
		_, body := get2(s, enPath(p), c)
		for _, m := range regexp.MustCompile(`(?:href|action)="(/[^"]*)"`).FindAllStringSubmatch(body, -1) {
			if h := m[1]; h != "/" && h != "/en" && !strings.HasPrefix(h, "/en/") && !strings.HasPrefix(h, "/static/") && !strings.HasPrefix(h, "/admin") &&
				h != stripEN(p) && !strings.HasPrefix(h, stripEN(p)+"?") { // the BM link of the language switch
				t.Errorf("%s has a link outside /en: %s", enPath(p), h)
			}
		}
	}
	_, body := get2(s, enPath("/trainer/"+slug), c)
	for _, want := range []string{`href="/en/trainer/` + slug + `/pdf"`, `href="/en/trainer"`, `href="/en/trainer/profil"`, "1 year<", "Download PDF"} {
		if !strings.Contains(body, want) {
			t.Errorf("English profile missing %q", want)
		}
	}
}

func TestEnglishRFQForm(t *testing.T) {
	s := newTestServer(t)
	mail := captureMail(s)
	_, body := get(t, s, "/en/corporate-training")
	for _, want := range []string{
		`action="/en/corporate-training#rfq"`,
		// Labels are English, values stay the canonical Malay names.
		`<option value="Pembangunan Pasukan">Team Development</option>`,
		`<option value="Kepimpinan &amp; Pengurusan">Leadership &amp; Management</option>`,
		`<option value="Lain-lain">Other</option>`,
		`href="/en/corporate-training?training_area=Pembangunan%20Pasukan#rfq"`,
		"Request a Quote (RFQ)", "Training area", "Send Request",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("/en/corporate-training missing %q", want)
		}
	}
	if strings.Contains(body, "Lain-lain</option>") {
		t.Error("English form still labels the other option in Malay")
	}

	// Invalid: English errors, 422.
	bad := validRFQ()
	bad.Set("organisation", " ")
	bad.Set("email", "nope")
	rec := authPost(t, s, "/en/corporate-training", withTS(bad), nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid RFQ = %d, want 422", rec.Code)
	}
	for _, want := range []string{"Please enter the organisation name.", "Please enter a valid email address.", "Please check the highlighted fields below."} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("English RFQ errors missing %q", want)
		}
	}
	if strings.Contains(rec.Body.String(), "Sila") {
		t.Error("English RFQ errors contain Malay")
	}
	if rfqCount(t, s) != 0 {
		t.Error("an invalid RFQ was saved")
	}

	// Valid: redirect stays under /en, the stored and emailed area is the Malay name.
	rec = authPost(t, s, "/en/corporate-training", withTS(validRFQ()), nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/corporate-training?terima-kasih=1#rfq" {
		t.Fatalf("valid RFQ = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	var area string
	if err := s.db.QueryRow(`SELECT training_area FROM rfq_requests`).Scan(&area); err != nil || area != "Pembangunan Pasukan" {
		t.Errorf("stored area = %q (%v), want the Malay name", area, err)
	}
	if m := mail.String(); !strings.Contains(m, "Bidang latihan: Pembangunan Pasukan") || strings.Contains(m, "Team Development") {
		t.Errorf("admin email is not the Malay original:\n%s", m)
	}
	_, body = get(t, s, "/en/corporate-training?terima-kasih=1")
	if !strings.Contains(body, "We have received your request") {
		t.Error("English thank-you missing")
	}
	// An English label is not a valid value: only the canonical name is accepted.
	enName := validRFQ()
	enName.Set("training_area", "Team Development")
	if rec := authPost(t, s, "/en/corporate-training", withTS(enName), nil); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Please choose a training area.") {
		t.Errorf("English area name as value = %d", rec.Code)
	}
}

func TestEnglishHubungiForm(t *testing.T) {
	s := newTestServer(t)
	mail := captureMail(s)
	rec := authPost(t, s, "/en/hubungi-kami", withTS(url.Values{"name": {""}, "email": {"x"}, "message": {""}}), nil)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid contact = %d", rec.Code)
	}
	for _, want := range []string{"Please enter your name.", "Please enter a valid email address.", "Please write your message.", `action="/en/hubungi-kami"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("English contact errors missing %q", want)
		}
	}
	rec = authPost(t, s, "/en/hubungi-kami", withTS(contactForm), nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/hubungi-kami?terima-kasih=1" {
		t.Fatalf("valid contact = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if !strings.Contains(mail.String(), "Mesej baharu dari borang Hubungi Kami") {
		t.Errorf("admin email is not the Malay original:\n%s", mail)
	}
	_, body := get(t, s, "/en/hubungi-kami?terima-kasih=1")
	if !strings.Contains(body, "Thank you! Your message has been sent.") {
		t.Error("English thank-you missing")
	}
}

func TestEnglishTrainerForms(t *testing.T) {
	s := newTestServer(t)
	captureMail(s)
	// Trainer Panel application.
	rec := authPost(t, s, "/en/trainer-panel", withTS(with(trainerForm, "phone", "1")), nil)
	if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "Please enter a valid phone number.") {
		t.Errorf("invalid application = %d", rec.Code)
	}
	rec = authPost(t, s, "/en/trainer-panel", withTS(trainerForm), nil)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/trainer-panel?terima-kasih=1" {
		t.Errorf("valid application = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	// Profile self-service.
	c := signUp(t, s, "edit@example.com")
	rec = authPost(t, s, "/en/trainer/profil", tpForm("display_name", "", "years", "99"), []*http.Cookie{c})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid profile = %d", rec.Code)
	}
	for _, want := range []string{"Please enter your name (maximum 100 characters).", "Please enter your years of experience (0 to 60).", `action="/en/trainer/profil"`, `data-year-many="years"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("English profile errors missing %q", want)
		}
	}
	rec = authPost(t, s, "/en/trainer/profil", tpForm(), []*http.Cookie{c})
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/trainer/profil?disimpan=1" {
		t.Errorf("valid profile = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if body := request(s, "/en/trainer/profil?disimpan=1", c).Body.String(); !strings.Contains(body, "Profile saved.") || !strings.Contains(body, "Classic") {
		t.Error("English saved notice or template labels missing")
	}
	// A logged-out visitor is sent to the English login.
	if rec := request(s, "/en/trainer/profil"); !strings.HasPrefix(rec.Header().Get("Location"), "/en/log-masuk?next=") {
		t.Errorf("logged-out edit -> %q", rec.Header().Get("Location"))
	}
	// The English PDF still renders.
	slug := tpSlug(t, s, "edit@example.com")
	if rec := request(s, "/en/trainer/"+slug+"/pdf", c); rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "application/pdf" {
		t.Errorf("English PDF = %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

func TestEnglishHomeQuoteFormLabels(t *testing.T) {
	s := newTestServer(t)
	_, en := get(t, s, "/en")
	for _, want := range []string{
		`value="Kepimpinan &amp; Pengurusan" checked><label for="area-0">Leadership &amp; Management</label>`,
		`value="Pembangunan Pasukan"><label for="area-2">Team Development</label>`,
	} {
		if !strings.Contains(en, want) {
			t.Errorf("/en quote form missing %q", want)
		}
	}
	_, ms := get(t, s, "/")
	if !strings.Contains(ms, `<label for="area-2">Pembangunan Pasukan</label>`) || strings.Contains(ms, "Team Development") {
		t.Error("Malay quote form changed")
	}
}

func TestEnglishProductWhatsApp(t *testing.T) {
	s := newTestServer(t)
	_, en := get(t, s, "/en/produk-digital")
	for _, want := range []string{
		"?text=Hello%2C%20I%20am%20interested%20in%20the%20digital%20product%20DISC%20at%20Work.",
		"?text=Hello%2C%20please%20let%20me%20know%20when%20the%20eBook%20NLP%20for%20Educators%20is%20available.", "Coming soon", "Notify me when it&#39;s ready",
		"?text=Hello%2C%20I%20would%20like%20to%20know%20about%20The%20Cave%20Academy%20digital%20products.",
		"NLP for Educators", "Using AI Practically, Safely and Effectively", "Workbooks &amp; Modules",
	} {
		if !strings.Contains(en, want) {
			t.Errorf("/en/produk-digital missing %q", want)
		}
	}
	_, ms := get(t, s, "/produk-digital")
	if !strings.Contains(ms, "?text=Salam%2C%20saya%20berminat") || strings.Contains(ms, "Hello") {
		t.Error("Malay product page changed")
	}
}

func TestEnglishTitlesAndDescriptions(t *testing.T) {
	s := newTestServer(t)
	for path, want := range map[string]string{
		"/en/corporate-training": "Request a corporate training programme",
		"/en/produk-digital":     "<title>Digital Products | The Cave Academy</title>",
		"/en/tentang-kami":       "<title>About Us | The Cave Academy</title>",
		"/en/hubungi-kami":       "<title>Contact Us | The Cave Academy</title>",
		"/en/trainer-panel":      "Join The Cave Academy",
		"/en/trainer":            "Meet The Cave Academy",
	} {
		if _, body := get(t, s, path); !strings.Contains(body, want) {
			t.Errorf("%s missing %q", path, want)
		}
	}
}

// ---- Part 3: accounts, Pelan, Ask!Jea chat and the crisis reply ----

var (
	part3Malay = []string{"Hubungi Kami", "Daftar", "Sila", " anda ", "Log Masuk", "Utama", "Bot anda", "Perlu langganan", "Sesi Baharu", "Sesi Bual Yang Lepas",
		"Soalan", " soalan ", "Tanya", "Lihat", "Langgan", "Kata laluan", "E-mel", "Baki", "hari ini", "bulan ini", "Contoh", "Pilih", "Masuk", "Bilik", "BILIK",
		"Kembali", "Hantar", "Salin", "Maaf", "Bacaan", "Nanti dahulu", "Perbualan", "Jawapan"}
	part3English = []string{"Sign Up", "Sign up", "Log In", "Log in", "New Chat", "Past Chats", "Example questions", "Unlock all", "Forgot your",
		"Subscribe", "Your bot", "Copy answer", "Subscription", "Password", "Ask on WhatsApp", "Enter Room", "Maybe later"}
)

func TestPart3PagesHaveNoLeftoverMalay(t *testing.T) {
	g := newBCLRig(t)
	s := g.s
	free := signUpWith(t, s, "free@example.com", "hr") // one bot: the others are locked, the popup is there
	open := signUp(t, s, "open@example.com")           // every bot
	paid := signUp(t, s, "paid@example.com")
	pid := g.plan("Pro", 2900, 20, 30, proLink)
	g.subscribe("paid@example.com", pid, -1, 29, "A")
	u := s.currentUserFromCookie(t, open)
	g.s.db.Exec(`INSERT INTO chat_sessions (user_id, bot, created_at) VALUES (?, 'hr', '2026-03-01 04:00:00')`, u.ID)

	type page struct {
		path   string
		cookie *http.Cookie
	}
	pages := []page{{"/daftar", nil}, {"/log-masuk", nil}, {"/lupa-kata-laluan", nil}, {"/log-keluar", open}, {"/pelan", nil}, {"/pelan", open}, {"/pelan", paid},
		{"/ai-nlp-bots", nil}, {"/ai-nlp-bots", free}, {"/ai-nlp-bots", open}, {"/ai-nlp-bots", paid}, {"/daftar?next=/ai-nlp-bots/stres", nil}}
	for _, b := range bots {
		pages = append(pages, page{"/ai-nlp-bots/" + b.Slug, nil}, page{"/ai-nlp-bots/" + b.Slug, free}, page{"/ai-nlp-bots/" + b.Slug, open}, page{"/ai-nlp-bots/" + b.Slug, paid})
	}
	for _, p := range pages {
		code, ms := get2(s, p.path, p.cookie)
		_, en := get2(s, enPath(p.path), p.cookie)
		if code != http.StatusOK || !strings.Contains(en, `<html lang="en"`) {
			t.Errorf("%s: status %d or not lang=en", p.path, code)
			continue
		}
		for _, bad := range part3Malay {
			if strings.Contains(en, bad) {
				t.Errorf("%s (cookie %v) still has Malay %q", enPath(p.path), p.cookie != nil, bad)
			}
		}
		for _, bad := range part3English {
			if strings.Contains(ms, bad) {
				t.Errorf("%s (cookie %v) has English %q", p.path, p.cookie != nil, bad)
			}
		}
		for _, m := range regexp.MustCompile(`(?:href|action)="(/[^"]*)"`).FindAllStringSubmatch(en, -1) {
			h := m[1]
			if h != "/" && h != "/en" && !strings.HasPrefix(h, "/en/") && !strings.HasPrefix(h, "/static/") && !strings.HasPrefix(h, "/admin") &&
				h != stripEN(strings.SplitN(p.path, "?", 2)[0]) && !strings.HasPrefix(h, stripEN(strings.SplitN(p.path, "?", 2)[0])+"?") { // the BM link of the switch
				t.Errorf("%s has a link outside /en: %s", enPath(p.path), h)
			}
		}
	}
	// A past session and the locked bot page, in English.
	_, en := get2(s, "/en/ai-nlp-bots/hr?sesi=1", open)
	if strings.Contains(en, "Bacaan") || strings.Contains(en, "Sesi lepas") {
		t.Error("English past-session view has Malay")
	}
	_, en = get2(s, "/en/ai-nlp-bots/stres", free)
	for _, want := range []string{"requires a subscription", "Your free account includes PICO for Management", "This bot is not a therapist, counsellor or medical service", "Befrienders KL on 03-7627 2929"} {
		if !strings.Contains(en, want) {
			t.Errorf("English locked stres page lacks %q", want)
		}
	}
}

func TestEnglishAuthMessagesAndFlow(t *testing.T) {
	s := newTestServer(t)
	for _, tc := range []struct {
		mut  func(url.Values)
		want string
	}{
		{func(v url.Values) { v.Set("name", "") }, "Please enter your name."},
		{func(v url.Values) { v.Set("email", "nope") }, "Please enter a valid email address."},
		{func(v url.Values) { v.Set("password", "short") }, "Your password must be at least 8 characters."},
		{func(v url.Values) { v.Set("password", strings.Repeat("x", 73)) }, "Your password is too long (maximum 72 characters)."},
		{func(v url.Values) { v.Set("bot", "") }, "Please choose one Ask!Jea bot."},
	} {
		f := signupForm("a@example.com")
		tc.mut(f)
		rec := authPost(t, s, "/en/daftar", f, nil)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("want %q, got %d", tc.want, rec.Code)
		}
	}
	authPost(t, s, "/en/daftar", signupForm("a@example.com"), nil)
	if rec := authPost(t, s, "/en/daftar", signupForm("a@example.com"), nil); !strings.Contains(rec.Body.String(), "This email is already registered. Please log in.") {
		t.Error("duplicate email message is not English")
	}
	rec := authPost(t, s, "/en/log-masuk", url.Values{"email": {"a@example.com"}, "password": {"wrong-pass"}}, nil)
	body := rec.Body.String()
	if rec.Code != http.StatusUnauthorized || !strings.Contains(body, "Incorrect email or password.") || !strings.Contains(body, "<title>Log In | The Cave Academy</title>") ||
		!strings.Contains(body, `action="/en/log-masuk"`) || !strings.Contains(body, `href="/en/lupa-kata-laluan"`) || !strings.Contains(body, `href="/en/daftar"`) {
		t.Errorf("English login failure page wrong: %d", rec.Code)
	}
	_, body = get(t, s, "/en/daftar?next=/en/ai-nlp-bots/hr")
	for _, want := range []string{"<title>Sign Up | The Cave Academy</title>", `href="/en/log-masuk?next=%2fen%2fai-nlp-bots%2fhr"`, `href="/en/terma"`, `href="/en/dasar-privasi"`, "Choose one Ask!Jea bot", "For educators and parents", `value="hr" checked`} {
		if !strings.Contains(body, want) {
			t.Errorf("/en/daftar lacks %q", want)
		}
	}
	// Too many attempts, in English.
	var last *httptest.ResponseRecorder
	for i := 0; i < 30; i++ {
		last = authPost(t, s, "/en/log-masuk", url.Values{"email": {"a@example.com"}, "password": {"x"}}, nil)
	}
	if !strings.Contains(last.Body.String(), "Too many attempts. Please try again in a few minutes.") {
		t.Error("rate-limit message is not English")
	}
}

func TestEnglishResetEmailAndPages(t *testing.T) {
	s, out := resetServer(t)
	signUp(t, s, "siti@example.com")
	rec := authPost(t, s, "/en/lupa-kata-laluan", url.Values{"email": {"siti@example.com"}}, nil)
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "If that email is registered") || !strings.Contains(body, "<title>Forgot Password | The Cave Academy</title>") {
		t.Errorf("English reset request page: %d", rec.Code)
	}
	mail := out.String()
	for _, want := range []string{"To: siti@example.com", "Subject: Reset your password", "You (or someone else) asked to reset the password", "expires in 1 hour",
		"http://site.test/en/reset-kata-laluan?token=", "If you did not ask for this"} {
		if !strings.Contains(mail, want) {
			t.Errorf("English reset mail lacks %q: %q", want, mail)
		}
	}
	for _, bad := range []string{"Anda", "Klik", "kata laluan", "Tetapkan"} {
		if strings.Contains(mail, bad) {
			t.Errorf("English reset mail has Malay %q", bad)
		}
	}
	token := tokenFrom(t, out)
	_, body = get(t, s, "/en/reset-kata-laluan?token="+token)
	if !strings.Contains(body, "Choose a new password") || !strings.Contains(body, `action="/en/reset-kata-laluan"`) || strings.Contains(body, "Simpan") {
		t.Error("English new-password page wrong")
	}
	if rec := authPost(t, s, "/en/reset-kata-laluan", url.Values{"token": {token}, "password": {"short"}}, nil); !strings.Contains(rec.Body.String(), "Your password must be at least 8 characters.") {
		t.Error("English reset length error missing")
	}
	if rec := authPost(t, s, "/en/reset-kata-laluan", url.Values{"token": {token}, "password": {"baru-12345"}}, nil); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en" {
		t.Errorf("reset from /en redirects to %q, want /en", rec.Header().Get("Location"))
	}
	if code, body := get(t, s, "/en/reset-kata-laluan?token="+token); code != http.StatusGone || !strings.Contains(body, "This link is invalid, has already been used or has expired.") || !strings.Contains(body, `href="/en/lupa-kata-laluan"`) {
		t.Errorf("English used-token page: %d", code)
	}

	// The same request from the Malay page stays Malay, with a plain link.
	out.Reset()
	askReset(t, s, "siti@example.com")
	mail = out.String()
	if !strings.Contains(mail, "Subject: Tetapkan semula kata laluan anda") || !strings.Contains(mail, "http://site.test/reset-kata-laluan?token=") || strings.Contains(mail, "/en/") {
		t.Errorf("Malay reset mail changed: %q", mail)
	}
}

// postEN posts a chat message under /en as the cookie's user, with or without the JS Accept header.
func (g *chatRig) postEN(slug, msg string, c *http.Cookie, hdr ...string) *httptest.ResponseRecorder {
	return authPost(g.t, g.s, "/en/ai-nlp-bots/"+slug, url.Values{"message": {msg}}, []*http.Cookie{c}, hdr...)
}

func (g *chatRig) postENJSON(slug, msg string, c *http.Cookie) (int, map[string]any) {
	rec := g.postEN(slug, msg, c, "Accept", "application/json")
	out := map[string]any{}
	json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestEnglishChatPostAndJSONMessages(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	// Without JS: redirect under /en, and the answer shows on the English page.
	if rec := g.postEN("hr", "Soalan", c); rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/ai-nlp-bots/hr#terkini" {
		t.Errorf("no-JS chat POST = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	// No-JS error: the page again, in English, with the draft kept.
	rec := g.postEN("hr", strings.Repeat("x", maxMsgRunes+1), c)
	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "Your question is too long (maximum 1000 characters).") || !strings.Contains(rec.Body.String(), `<html lang="en"`) {
		t.Errorf("no-JS error page: %d", rec.Code)
	}
	// JSON path.
	if code, out := g.postENJSON("hr", "  ", c); code != http.StatusBadRequest || out["error"] != "Please type your question." {
		t.Errorf("empty question: %d %v", code, out)
	}
	g.s.config.OpenRouterKey = ""
	code, out := g.postENJSON("hr", "Soalan", c)
	if msg, _ := out["error"].(string); code != http.StatusServiceUnavailable || !strings.HasPrefix(msg, "Sorry, the chatbot has not been set up yet.") || !strings.Contains(msg, waURL) {
		t.Errorf("no key: %d %q", code, msg)
	}
	g.s.config.OpenRouterKey = "sk-test-key"
	for i := 0; i < freeDaily; i++ {
		g.postENJSON("hr", "Soalan", c)
	}
	code, out = g.postENJSON("hr", "Lagi", c)
	msg, _ := out["error"].(string)
	if code != http.StatusTooManyRequests || !strings.Contains(msg, "You have used today's question limit") || !strings.Contains(msg, "https://thecaveacademy.com/en/pelan") || out["remaining"] != float64(0) {
		t.Errorf("daily limit: %d %v", code, out)
	}
	// Monthly limit of a subscription.
	rig := &bclRig{t: t, s: g.s, clock: g.clock}
	c2 := signUp(t, g.s, "ali@example.com")
	rig.subscribe("ali@example.com", rig.plan("Pro", 2900, 1, 30, proLink), -1, 29, "A")
	g.postENJSON("hr", "Satu", c2)
	if _, out = g.postENJSON("hr", "Dua", c2); !strings.Contains(out["error"].(string), "You have used this month's question limit (1 questions a month).") {
		t.Errorf("monthly limit: %v", out)
	}
	// A free account's locked bot.
	c3 := signUpWith(t, g.s, "nur@example.com", "hr")
	code, out = g.postENJSON("educators", "Hai", c3)
	msg, _ = out["error"].(string)
	if code != http.StatusForbidden || !strings.HasPrefix(msg, "This bot requires a subscription. Your free account can only use PICO for Management.") || !strings.HasSuffix(msg, "/en/pelan") {
		t.Errorf("locked bot: %d %q", code, msg)
	}
	// Logged out: JSON says log in, and points to the English login.
	rec = authPost(t, g.s, "/en/ai-nlp-bots/hr", url.Values{"message": {"hai"}}, nil, "Accept", "application/json")
	var lo map[string]any
	json.Unmarshal(rec.Body.Bytes(), &lo)
	if rec.Code != http.StatusUnauthorized || lo["error"] != "Please log in to ask a question." || lo["login"] != "/en/log-masuk?next=/en/ai-nlp-bots/hr" {
		t.Errorf("logged-out JSON: %d %v", rec.Code, lo)
	}
	// Session list and "new session" stay under /en; the Malay form is untouched.
	body := request(g.s, "/en/ai-nlp-bots/hr", c).Body.String()
	if !strings.Contains(body, `action="/en/ai-nlp-bots/hr/sesi-baharu"`) || !strings.Contains(body, `action="/en/ai-nlp-bots/hr"`) {
		t.Error("English chat forms are not under /en")
	}
	for path, want := range map[string]string{
		"/en/ai-nlp-bots/hr": `data-t-retry="Try again"`, "/ai-nlp-bots/hr": `data-t-retry="Cuba lagi"`,
	} {
		if b := request(g.s, path, c).Body.String(); !strings.Contains(b, want) {
			t.Errorf("%s lacks %s", path, want)
		}
	}
	// The script carries no wording of its own.
	_, js := get(t, g.s, "/static/js/chat.js")
	for _, bad := range []string{"Maaf", "Sila", "Cuba lagi", "Disalin", "menaip", "Salin"} {
		if strings.Contains(js, bad) {
			t.Errorf("chat.js has hard-coded Malay %q", bad)
		}
	}
}

func TestEnglishSessionsAndPlanDates(t *testing.T) {
	g := newChatRig(t)
	rig := &bclRig{t: t, s: g.s, clock: g.clock}
	c := signUp(t, g.s, "siti@example.com")
	uid := g.userID(t, "siti@example.com")
	g.seed(t, uid, "hr", "2026-03-02 12:40:00", "Soalan lama", "Jawapan lama")
	g.send("hr", "Soalan semasa", c)
	rig.subscribe("siti@example.com", rig.plan("Ask!Jea Pro", 9900, 1000, 365, proLink), -1, 29, "A")
	for path, wants := range map[string][]string{
		"/en/ai-nlp-bots/hr": {"Past Chats", "2 Mar 2026, 8:40 pm", "Questions left this month"},
		"/ai-nlp-bots/hr":    {"Sesi Bual Yang Lepas", "2 Mac 2026, 8:40 mlm", "Baki soalan bulan ini"},
		"/ai-nlp-bots":       {"Pelan Ask!Jea Pro hingga 08/04/2026"},
		"/en/ai-nlp-bots":    {"Ask!Jea Pro plan until 8 Apr 2026", "Questions left this month"},
		"/en/pelan":          {"Active subscription: Ask!Jea Pro plan until 8 Apr 2026"},
	} {
		body := request(g.s, path, c).Body.String()
		for _, want := range wants {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", path, want)
			}
		}
	}
	// A past session read-only, in English.
	body := request(g.s, "/en/ai-nlp-bots/hr?sesi=1", c).Body.String()
	if !strings.Contains(body, "Past session, 2 Mar 2026, 8:40 pm.") || !strings.Contains(body, "Read only.") {
		t.Error("English read-only session bar wrong")
	}
	for in, want := range map[string]string{
		"2026-12-09 12:40:00": "9 Dec 2026, 8:40 pm",
		"2026-12-02 01:14:00": "2 Dec 2026, 9:14 am",
		"2026-11-27 16:02:00": "28 Nov 2026, 12:02 am",
		"2026-03-10 04:05:00": "10 Mar 2026, 12:05 pm",
	} {
		if got := sesiTime("en", in); got != want {
			t.Errorf("sesiTime(en, %q) = %q, want %q", in, got, want)
		}
	}
	p := Plan{MonthlyQuestions: 1000, Days: 365}
	if p.QuotaEN() != "1,000 questions a month" || p.DurationEN() != "365 days" || (Plan{Days: 1}).DurationEN() != "1 day" || (Plan{}).QuotaEN() != "Unlimited questions every month" {
		t.Error("English plan quota or duration wrong")
	}
}

func TestEnglishPelanAndPlansPopup(t *testing.T) {
	g := newBCLRig(t)
	_, body := get(t, g.s, "/en/pelan")
	if !strings.Contains(body, "Subscription plans coming soon") || !strings.Contains(body, "<title>Subscription Plans | The Cave Academy</title>") {
		t.Error("English empty pelan page wrong")
	}
	g.plan("Ask!Jea Pro", 9900, 1000, 365, proLink)
	_, body = get(t, g.s, "/en/pelan")
	for _, want := range []string{"Ask!Jea Pro", "RM99", "365 days", "1,000 questions a month", "Valid for 365 days", "All Ask!Jea bots", `href="/en/daftar?next=/en/pelan"`, `href="/en/log-masuk?next=/en/pelan"`, "Subscribe", "the same email as your account"} {
		if !strings.Contains(body, want) {
			t.Errorf("English pelan lacks %q", want)
		}
	}
	c := signUpWith(t, g.s, "siti@example.com", "hr")
	body = request(g.s, "/en/ai-nlp-bots/hr", c).Body.String()
	for _, want := range []string{"Unlock all four Ask!Jea bots", `href="/en/pelan">View plans and prices`, "Maybe later", "Upgrade to unlock all bots", "Your bot", "Coach Adam Yusuf&#39;s NLP approach"} {
		if !strings.Contains(body, want) {
			t.Errorf("English subscription popup lacks %q", want)
		}
	}
}

func TestEnglishBotCopy(t *testing.T) {
	s := newTestServer(t)
	for _, b := range bots {
		if b.DescEN == "" || b.CTAEN == "" || len(b.ExamplesEN) != len(b.Examples) || botAudienceEN[b.Slug] == "" {
			t.Errorf("bot %s lacks English copy", b.Slug)
		}
		_, body := get(t, s, "/en/ai-nlp-bots/"+b.Slug)
		for _, want := range append([]string{b.DescEN, botAudienceEN[b.Slug]}, b.ExamplesEN...) {
			if !strings.Contains(body, html.EscapeString(want)) {
				t.Errorf("/en/ai-nlp-bots/%s lacks %q", b.Slug, want)
			}
		}
		if want := `<meta name="description" content="` + html.EscapeString(b.DescEN) + `">`; !strings.Contains(body, want) {
			t.Errorf("/en/ai-nlp-bots/%s description is not the English one", b.Slug)
		}
	}
	_, body := get(t, s, "/en/ai-nlp-bots/stres")
	if !strings.Contains(body, "This bot is not a therapist, counsellor or medical service. If you are in crisis, call 999 or Befrienders KL on 03-7627 2929 (24 hours).") || strings.Contains(body, "bukan ahli terapi") {
		t.Error("English stres notice missing")
	}
	_, body = get(t, s, "/en/ai-nlp-bots")
	for _, want := range []string{"<title>Ask!Jea | The Cave Academy</title>", "An NLP-based AI companion", "?text=Hello%2C%20I%20would%20like%20to%20know%20about%20the%20Ask%21Jea%20plans", "Example questions"} {
		if !strings.Contains(body, want) {
			t.Errorf("English landing lacks %q", want)
		}
	}
	_, ms := get(t, s, "/ai-nlp-bots")
	if !strings.Contains(ms, "?text=Salam%2C%20saya%20ingin%20tahu%20tentang%20pelan") {
		t.Error("Malay landing WhatsApp message changed")
	}
}

// The numbers in a reply, as a set.
func phoneNumbers(s string) map[string]bool {
	out := map[string]bool{}
	for _, m := range regexp.MustCompile(`\d[\d -]*\d`).FindAllString(s, -1) {
		out[strings.TrimSpace(m)] = true
	}
	return out
}

func TestEnglishCrisisReply(t *testing.T) {
	// Same services and numbers in both languages.
	ms, en := phoneNumbers(crisisReply), phoneNumbers(crisisReplyEN)
	for _, n := range []string{"999", "03-7627 2929", "15555", "15999", "019-261 5999"} {
		if !ms[n] || !en[n] {
			t.Errorf("number %q missing (Malay %v, English %v)", n, ms[n], en[n])
		}
	}
	if len(ms) != len(en) {
		t.Errorf("number sets differ: %v vs %v", ms, en)
	}
	for _, want := range []string{"Befrienders KL", "HEAL", "Talian Kasih"} {
		if !strings.Contains(crisisReplyEN, want) || !strings.Contains(crisisReply, want[:min(len(want), 5)]) {
			t.Errorf("service %q missing", want)
		}
	}

	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	// English phrase on the English page: English reply, model not called, stored.
	code, out := g.postENJSON("stres", "I want to die", c)
	if reply, _ := out["reply"].(string); code != http.StatusOK || reply != crisisReplyEN || out["remaining"] != float64(freeDaily-1) {
		t.Fatalf("English crisis: %d %v", code, out)
	}
	assertHelpLines(t, crisisReplyEN)
	// Malay phrase on the English page: the reply follows the page.
	if _, out = g.postENJSON("hr", "saya nak bunuh diri", c); out["reply"] != crisisReplyEN {
		t.Errorf("Malay phrase on /en: %v", out["reply"])
	}
	// English phrase on the Malay page: still caught, Malay reply.
	if _, out = g.sendJSON("hr", "I want to kill myself", c); out["reply"] != crisisReply {
		t.Errorf("English phrase on the Malay page: %v", out["reply"])
	}
	// No JS, on a bot the account may not use, and with no limit left: still the English reply.
	rec := g.postEN("stres", "no reason to live", c)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/en/ai-nlp-bots/stres#terkini" {
		t.Fatalf("no-JS crisis = %d -> %q", rec.Code, rec.Header().Get("Location"))
	}
	if body := request(g.s, "/en/ai-nlp-bots/stres", c).Body.String(); !strings.Contains(body, "I am an AI bot, not a crisis service") || !strings.Contains(body, "Befrienders KL: 03-7627 2929 (24 hours)") {
		t.Error("English crisis reply not on the page")
	}
	c2 := signUpWith(t, g.s, "ali@example.com", "hr") // stres is locked for this account
	if _, out = g.postENJSON("stres", "end my life", c2); out["reply"] != crisisReplyEN {
		t.Errorf("locked bot: %v", out)
	}
	if g.or.count() != 0 {
		t.Error("the model was called for a crisis message")
	}
}

func TestSystemMessageTellsTheModelAboutTheEnglishSite(t *testing.T) {
	g := newChatRig(t)
	c := signUp(t, g.s, "siti@example.com")
	u := g.s.currentUserFromCookie(t, c)
	bot, _ := findBot("hr")
	en, _ := withLang(httptest.NewRequest(http.MethodPost, "/en/ai-nlp-bots/hr", nil))
	ms := httptest.NewRequest(http.MethodPost, "/ai-nlp-bots/hr", nil)
	if sys := g.s.systemMessage(en, u, bot, "Hai", ""); !strings.HasSuffix(sys, englishSiteNote) {
		t.Error("English system message lacks the English-site line at the end")
	}
	if sys := g.s.systemMessage(ms, u, bot, "Hai", ""); strings.Contains(sys, englishSiteNote) || sys != systemPrompt(bot, u.Name)+g.s.coreContext(bot)+g.s.knowledgeContext(bot, "Hai ") {
		t.Error("Malay system message changed")
	}
	// End to end: what the model actually receives.
	g.postENJSON("hr", "Hai", c)
	msgs := g.or.last()["messages"].([]any)
	if sys := msgs[0].(map[string]any)["content"].(string); !strings.Contains(sys, englishSiteNote) {
		t.Error("the model was not told about the English site")
	}
	g.sendJSON("hr", "Hai lagi", c)
	msgs = g.or.last()["messages"].([]any)
	if sys := msgs[0].(map[string]any)["content"].(string); strings.Contains(sys, englishSiteNote) {
		t.Error("the Malay page tells the model about the English site")
	}
}

func TestEnglishCopyReview(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567"} {
		if got := thousands(n); got != want {
			t.Errorf("thousands(%d) = %q, want %q", n, got, want)
		}
	}
	s := newTestServer(t)
	for _, p := range []string{"/en/log-masuk", "/en/daftar", "/en/lupa-kata-laluan", "/en/no-such-page"} {
		_, body := get(t, s, p)
		if !strings.Contains(body, defaultDescriptionEN) || strings.Contains(body, defaultDescription) {
			t.Errorf("%s: meta description is not the English default", p)
		}
	}
	_, body := get(t, s, "/en")
	for _, want := range []string{">Programmes ", "Programme &amp; Training Highlights", "Remove 5 participants"} {
		if !strings.Contains(body, want) {
			t.Errorf("/en missing %q", want)
		}
	}
	_, ms := get(t, s, "/")
	if !strings.Contains(ms, "Sorotan Program &amp; Latihan") {
		t.Error("Malay home lost its programme heading")
	}
}

// ---- Part 4: Privacy Policy and Terms of Use ----

var (
	part4Malay = []string{"Dasar Privasi", "Terma Penggunaan", "Kemas kini", " anda ", "Sila ", " kami ", "Kuki", "Akaun", "Hubungi", "bersetuju", "laman web",
		"Tempoh simpanan", "Keselamatan", "Hak anda", "soalan", "dikendalikan", "Pelan", "Pihak ketiga", "Perubahan", "Kanak-kanak", "Jawapan AI", "Undang-undang"}
	part4English = []string{"Last updated", "Privacy Policy", "Terms of Use", "Personal Data Protection Act", "This English version", "Cookies", "Your rights",
		"Retention period", "Children", "Contact us", "Contact Us", "Third-party", "Governing law", "Permitted use"}
	part4Fact = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+|\bRM\s?[\d,.]+|[A-Z]*\d[\d-]*[A-Za-z]?\b`)
	part4Tags = regexp.MustCompile(`<[^>]*>`)
)

func TestLegalPagesEnglish(t *testing.T) {
	s := newTestServer(t)
	for _, tc := range []struct{ ms, title, updated, other string }{
		{"/dasar-privasi", "<title>Privacy Policy | The Cave Academy</title>", "Last updated: 11 December 2026", "/en/terma"},
		{"/terma", "<title>Terms of Use | The Cave Academy</title>", "Last updated: 11 December 2026", "/en/dasar-privasi"},
	} {
		code, ms := get(t, s, tc.ms)
		_, en := get(t, s, enPath(tc.ms))
		if code != http.StatusOK || !strings.Contains(en, `<html lang="en"`) {
			t.Errorf("%s: status %d or not lang=en", tc.ms, code)
			continue
		}
		for _, want := range []string{tc.title, tc.updated, `<a href="` + tc.ms + `">Malay version</a>, the Malay version prevails.`, `href="` + tc.other + `"`} {
			if !strings.Contains(en, want) {
				t.Errorf("%s missing %q", enPath(tc.ms), want)
			}
		}
		if strings.Contains(ms, "This English version") || strings.Contains(ms, "Malay version") {
			t.Errorf("%s has the English prevailing-language line", tc.ms)
		}
		for _, bad := range part4Malay {
			if strings.Contains(en, bad) {
				t.Errorf("%s still has Malay %q", enPath(tc.ms), bad)
			}
		}
		for _, bad := range part4English {
			if strings.Contains(ms, bad) {
				t.Errorf("%s has English %q", tc.ms, bad)
			}
		}
		// Every email address, phone number, amount and number in the Malay page must survive the translation.
		// Only the text from the legal body to the end of its section, so the layout's own numbers cannot hide a drop.
		plain := func(b string) string {
			_, b, _ = strings.Cut(b, `<div class="legal__body">`)
			b, _, _ = strings.Cut(b, "</section>")
			return strings.ReplaceAll(html.UnescapeString(part4Tags.ReplaceAllString(b, " ")), "\u00a0", " ")
		}
		enText := plain(en)
		for _, f := range part4Fact.FindAllString(plain(ms), -1) {
			if !regexp.MustCompile(`(?:^|[^\w.-])` + regexp.QuoteMeta(f) + `(?:$|[^\w-])`).MatchString(enText) {
				t.Errorf("%s dropped %q from the Malay page", enPath(tc.ms), f)
			}
		}
		for _, m := range regexp.MustCompile(`href="(/[^"]*)"`).FindAllStringSubmatch(en, -1) {
			if h := m[1]; h != tc.ms && h != "/" && !strings.HasPrefix(h, "/en") && !strings.HasPrefix(h, "/static/") {
				t.Errorf("%s has a link outside /en: %s", enPath(tc.ms), h)
			}
		}
	}
}
