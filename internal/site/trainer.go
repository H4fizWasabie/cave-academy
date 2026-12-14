package site

import (
	"log"
	"net/http"
	"strconv"
)

func (s *Server) trainerPanel(w http.ResponseWriter, r *http.Request) {
	page := Page{Title: "Trainer Panel",
		Description: tr(r, "Sertai rangkaian jurulatih profesional The Cave Academy. Daftar sebagai Trainer Panel dan kongsikan kepakaran anda.",
			"Join The Cave Academy's network of professional trainers. Apply as a Trainer Panel member and share your expertise."),
		Nav: "program", Crumb: "Trainer Panel", CSS: []string{"pages"}}
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		page.Data = formView{Thanks: r.URL.Query().Get("terima-kasih") == "1"}
		s.render(w, "trainer", page)
	case http.MethodPost:
		if !s.formAllowed(w, r) {
			return
		}
		fields := [][2]string{{"name", "Nama"}, {"email", "E-mel"}, {"phone", "Telefon"}, {"expertise", "Bidang kepakaran"}, {"years_experience", "Tahun pengalaman"}, {"bio", "Bio ringkas"}}
		v, ok := readForm(w, r, "name", "email", "phone", "expertise", "years_experience", "bio")
		if !ok {
			return
		}
		if !s.isBot(r) {
			errs := map[string]string{}
			require(errs, v, "name", 100, tr(r, "Sila masukkan nama anda.", "Please enter your name."))
			if !validEmail(v["email"]) {
				errs["email"] = tr(r, "Sila masukkan alamat e-mel yang sah.", "Please enter a valid email address.")
			}
			if !validPhone(v["phone"]) {
				errs["phone"] = tr(r, "Sila masukkan nombor telefon yang sah.", "Please enter a valid phone number.")
			}
			require(errs, v, "expertise", 200, tr(r, "Sila nyatakan bidang kepakaran anda.", "Please tell us your areas of expertise."))
			years, err := strconv.Atoi(v["years_experience"])
			if err != nil || years < 0 || years > 60 {
				errs["years_experience"] = tr(r, "Sila masukkan tahun pengalaman (0 hingga 60).", "Please enter your years of experience (0 to 60).")
			}
			if len([]rune(v["bio"])) > 2000 {
				errs["bio"] = tr(r, "Bio terlalu panjang (maksimum 2000 aksara).", "The bio is too long (maximum 2000 characters).")
			}
			if len(errs) > 0 {
				page.Data = formView{V: v, Err: errs}
				s.renderStatus(w, http.StatusUnprocessableEntity, "trainer", page)
				return
			}
			if _, err := s.db.Exec("INSERT INTO trainer_applications (name, email, phone, expertise, years_experience, bio) VALUES (?, ?, ?, ?, ?, ?)",
				v["name"], v["email"], v["phone"], v["expertise"], years, v["bio"]); err != nil {
				log.Printf("save trainer application: %v", err)
				http.Error(w, tr(r, "Ralat dalaman", "Internal error"), http.StatusInternalServerError)
				return
			}
			s.formSaved(r)
			s.notifyAdmin("Permohonan baharu Trainer Panel", v, fields)
		}
		http.Redirect(w, r, lp(r, "/trainer-panel?terima-kasih=1"), http.StatusSeeOther)
	default:
		http.Error(w, tr(r, "Kaedah tidak dibenarkan", "Method not allowed"), http.StatusMethodNotAllowed)
	}
}
