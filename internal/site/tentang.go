package site

import "net/http"

func (s *Server) tentang(w http.ResponseWriter, r *http.Request) {
	s.render(w, "tentang", Page{Title: tr(r, "Tentang Kami", "About Us"),
		Description: tr(r, "The Cave Academy ialah platform pembangunan kompetensi yang menggabungkan AI, NLP dan pengalaman latihan praktikal. Empower Minds. Shape Leaders.",
			"The Cave Academy is a competency development platform that combines AI, NLP and practical training experience. Empower Minds. Shape Leaders."),
		Nav: "tentang", Crumb: tr(r, "Tentang Kami", "About Us"), CSS: []string{"pages"}})
}
