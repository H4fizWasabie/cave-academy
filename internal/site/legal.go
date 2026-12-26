package site

import "net/http"

// Both pages are static Malay text in templates/privasi.html and terma.html.
// Both pages carry the English text under {{if .EN}}; the Malay prevails.
// Keep legalUpdated and legalUpdatedEN in step when the text changes.
const (
	legalUpdated   = "11 Disember 2026"
	legalUpdatedEN = "11 December 2026"
)

func (s *Server) privasi(w http.ResponseWriter, r *http.Request) {
	s.render(w, "privasi", Page{
		Title: tr(r, "Dasar Privasi", "Privacy Policy"), Crumb: tr(r, "Dasar Privasi", "Privacy Policy"), CSS: []string{"legal"}, Data: tr(r, legalUpdated, legalUpdatedEN),
		Description: tr(r, "Dasar Privasi The Cave Academy: data peribadi yang kami kumpul, tujuan, pemproses data, tempoh simpanan dan hak anda di bawah PDPA 2010.",
			"The Cave Academy Privacy Policy: the personal data we collect, why, our data processors, retention periods and your rights under the PDPA 2010."),
	})
}

func (s *Server) terma(w http.ResponseWriter, r *http.Request) {
	s.render(w, "terma", Page{
		Title: tr(r, "Terma Penggunaan", "Terms of Use"), Crumb: tr(r, "Terma Penggunaan", "Terms of Use"), CSS: []string{"legal"}, Data: tr(r, legalUpdated, legalUpdatedEN),
		Description: tr(r, "Terma Penggunaan The Cave Academy: penggunaan yang dibenarkan, akaun, hak cipta dan liabiliti.",
			"The Cave Academy Terms of Use: permitted use, accounts, copyright and liability."),
	})
}
