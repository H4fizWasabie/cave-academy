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
		`href="#h-down"`, `class="hero__more"`, `href="#reg-title"`, "Mohon Sebut Harga", "Cuba Ask!Jea Percuma", "pasukan The Cave Consult (TCC)</strong> dan rakan AI kami",
		`href="#mula"`, `href="#bilik"`, `id="bilik"`, `id="mula"`,
		"Berdaftar dan diiktiraf", "Penyedia Latihan Berdaftar HRD Corp", "Jurulatih Bertauliah JPK",
		"About <em>The Cave Consult (TCC)</em>", "home-pdrm-bukit-aman.jpg", "Kenali PICO", "Different Needs. Specialised AI.",
		"PICO for <span>Educators &amp; Parents</span>", "PICO for <span>Sales &amp; Marketing</span>",
		"PICO for <span>Management</span>", "PICO for <span>Self-Development</span>",
		"Membantu pendidik dan ibu bapa memahami tingkah laku", "Membantu pemimpin mengurus pasukan",
		"Mula Berbual", `href="/ai-nlp-bots/educators"`, `href="/ai-nlp-bots/sales-marketing"`, `href="/ai-nlp-bots/hr"`, `href="/ai-nlp-bots/stres"`,
		"bot c-blue", "bot c-green", "bot c-sun", "bot c-violet",
		"Bot ini bukan ahli terapi", "Befrienders KL 03-7627 2929",
		"Akaun percuma: pilih satu bot dan tanya 5 soalan sehari. Langgan untuk menggunakan keempat-empat bot.", `href="/daftar?next=/ai-nlp-bots"`,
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
	} {
		if strings.Contains(body, bad) {
			t.Errorf("home should not contain %q", bad)
		}
	}
	// Section order: hero, registrations, about, meet, bot cards, carousel, videos, quote form, trainer band.
	last := -1
	for _, id := range []string{`id="hello"`, `id="reg-title"`, `id="about-h"`, `id="meet-h"`, `id="bilik"`, `id="prog-h"`, `id="vid-h"`, `id="mula"`, `id="tr-title"`} {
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
