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
		"Berdaftar &amp; diiktiraf", "Penyedia Latihan Berdaftar HRD Corp", "Jurulatih Bertauliah JPK",
		"Produk Digital", ">Educators</a>", ">Pengurusan Stres</a>",
		`href="/ai-nlp-bots/hr"`, "Coach Adam Daniel", `href="/tentang-kami"`, "Kenali Coach Adam",
		`action="/corporate-training#rfq"`, `method="get"`, `name="training_area"`, `name="participants"`,
		`value="AI, NLP &amp; Komunikasi Berimpak"`,
		"Bot ini bukan ahli terapi", "Befrienders KL 03-7627 2929", "Akaun percuma: 5 soalan sehari untuk satu bot pilihan anda",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("home missing %q", want)
		}
	}
	if strings.Contains(body, "Digital Products") {
		t.Error("home still has the English title Digital Products")
	}
}
