package site

import (
	"net/http"
	"strings"
	"testing"
)

func TestHomeContent(t *testing.T) {
	s := newTestServer(t)
	code, body := get(t, s, "/")
	if code != http.StatusOK {
		t.Fatalf("GET / = %d, want 200", code)
	}
	for _, want := range []string{
		"Transforming People. Empowering Organisations.", "Coach Adam Yusuf", "Founder, The Cave Consult (TCC)",
		"/static/img/coach-adam-yusuf.webp", `width="720" height="1080"`, "E.M.B.M (Hons) UMPSA", "D.M.MIM",
		"Empower Minds. Shape Leaders.", "24/7 JUST FOR U", "Malaysia's First Integrated NLP-Driven Conversational AI Platform for Human Development.",
		`href="#h-down"`, `class="hero__more"`, `href="#reg-title"`, "Mohon Sebut Harga", "pasukan The Cave Consult (TCC)</strong> dan rakan AI kami",
		`href="#mula"`, `id="mula"`,
		"Berdaftar dan diiktiraf", "Penyedia Latihan Berdaftar HRD Corp", "Jurulatih Bertauliah JPK",
		"About <em>The Cave Consult (TCC)</em>", "home-pdrm-bukit-aman.jpg", "Kenali PICO",
		"Kenali Ask!Jea", "Buka askjea.com", `href="https://askjea.com"`,
		"Sorotan Program &amp; Latihan", `class="car__track"`, "Tonton Video",
		`href="https://youtube.com/shorts/noOGvXARZPA"`, `href="https://youtube.com/shorts/WrWGMAlpk6s"`, `href="https://youtube.com/shorts/IbU1CeYByAQ"`,
		`rel="noopener"`, `aria-label="Tonton video testimoni 1 di YouTube"`,
		`action="/corporate-training#rfq"`, `method="get"`, `name="training_area"`, `name="participants"`,
		`value="AI, NLP &amp; Komunikasi Berimpak"`,
		`href="/trainer-panel"`, "/static/js/home.js",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing %q", want)
		}
	}
	for _, bad := range []string{
		"Digital Products", "Pratonton", "contoh", "style=", "<style", "onsubmit", "onclick", "<iframe", "Coach Adam Daniel",
		"Selamat datang ke", "coach-adam-yusuf.jpg", "Pioneering AI-Powered NLP", "meningkatkan keupayaan", `id="chat"`, "Begini kita bekerjasama", "HR &amp; People", "Pengurusan Stres", "https://i.ytimg.com", "youtube-nocookie",
		"/ai-nlp-bots", "/daftar", "Cuba Ask!Jea Percuma", "#bilik", `id="bilik"`, "botgrid", "PICO for <span>", "/static/img/bot-",
	} {
		if strings.Contains(body, bad) {
			t.Errorf("home should not contain %q", bad)
		}
	}
	// Section order: hero, registrations, about, meet, carousel, videos, quote form, trainer band.
	last := -1
	for _, id := range []string{`id="hello"`, `id="reg-title"`, `id="about-h"`, `id="meet-h"`, `id="prog-h"`, `id="vid-h"`, `id="mula"`, `id="tr-title"`} {
		i := strings.Index(body, id)
		if i < last {
			t.Errorf("home section %s is out of order", id)
		}
		last = i
	}
	if strings.Contains(body, "Tonton Video Pengenalan") {
		t.Error("intro video link shown without INTRO_VIDEO_URL")
	}
}

func TestEnglishHomePointsToAskJea(t *testing.T) {
	_, body := get(t, newTestServer(t), "/en")
	for _, want := range []string{"Meet Ask!Jea", "Open askjea.com", `href="https://askjea.com/en"`} {
		if !strings.Contains(body, want) {
			t.Errorf("/en home missing %q", want)
		}
	}
	for _, bad := range []string{"/ai-nlp-bots", "/en/daftar", "Try Ask!Jea for Free", "#bilik", "botgrid", "/static/img/bot-"} {
		if strings.Contains(body, bad) {
			t.Errorf("/en home should not contain %q", bad)
		}
	}
}

func TestHomeTrainerBand(t *testing.T) {
	s := newTestServer(t)
	_, none := get(t, s, "/")
	if strings.Contains(none, "Barisan Cave Trainer") || strings.Contains(none, `href="/trainer/`) {
		t.Error("home shows a trainer band with no live trainers")
	}
	for _, want := range []string{"Sertai Trainer Panel", "Anda seorang jurulatih?", `href="/trainer-panel"`} {
		if !strings.Contains(none, want) {
			t.Errorf("home without trainers missing %q", want)
		}
	}

	for _, n := range []struct{ email, name, expertise string }{
		{"a@example.com", "Ana Alias", "NLP, Kepimpinan, Komunikasi"},
		{"b@example.com", "Budi Bakar", "AI"},
		{"c@example.com", "Cika Cahaya", "Lain"},
		{"d@example.com", "Dina Dahan", "Strategi"},
		{"e@example.com", "Edi Tersembunyi", "Rahsia"},
	} {
		c := signUp(t, s, n.email)
		if code := tpSave(t, s, c, tpForm("display_name", n.name, "expertise", n.expertise, "headline", "Headline "+n.name)); code != http.StatusSeeOther {
			t.Fatalf("save %s = %d", n.name, code)
		}
		tpSet(t, s, tpSlug(t, s, n.email), "cave_trainer", n.email != "e@example.com")
	}
	_, body := get(t, s, "/")
	for _, want := range []string{
		"Barisan Cave Trainer", `href="/trainer/ana-alias"`, `href="/trainer/budi-bakar"`, `href="/trainer/cika-cahaya"`,
		"Headline Ana Alias", ">AA</span>", "<span>NLP</span>", "<span>Kepimpinan</span>", `href="/trainer-panel"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home with trainers missing %q", want)
		}
	}
	for _, bad := range []string{"Komunikasi</span>", "dina-dahan", "Edi Tersembunyi", `id="tr-title">Sertai`} {
		if strings.Contains(body, bad) {
			t.Errorf("home with trainers should not contain %q (max 3 cards, 2 tags, live only)", bad)
		}
	}
}
