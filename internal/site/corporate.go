package site

import (
	"fmt"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// trainingArea is one "Bidang Latihan Popular" session row; its Name is also a
// training-area option in the RFQ form and is stored as is in rfq_requests.
// Name is the canonical (Malay) value that is submitted, stored and emailed;
// NameEN and DescriptionEN are only for display on /en (see Label and Blurb).
type trainingArea struct {
	Name, Description, NameEN, DescriptionEN string
}

var trainingAreas = []trainingArea{
	{"Kepimpinan & Pengurusan", "Memimpin pasukan, membuat keputusan dan mengurus prestasi.",
		"Leadership & Management", "Leading teams, making decisions and managing performance."},
	{"Keberkesanan Organisasi", "Memperbaiki cara kerja dan kerjasama antara jabatan.",
		"Organisational Effectiveness", "Improving ways of working and collaboration between departments."},
	{"Pembangunan Pasukan", "Membina kepercayaan, komunikasi dan kerjasama dalam pasukan.",
		"Team Development", "Building trust, communication and collaboration within teams."},
	{"AI, NLP & Komunikasi Berimpak", "AI praktikal, NLP dan komunikasi yang meyakinkan untuk kerja harian.",
		"AI, NLP & Impactful Communication", "Practical AI, NLP and persuasive communication for everyday work."},
}

// Label is the area name shown in lang; the form value stays Name.
func (a trainingArea) Label(lang string) string {
	if lang == "en" {
		return a.NameEN
	}
	return a.Name
}

// Blurb is the one-line description shown in lang.
func (a trainingArea) Blurb(lang string) string {
	if lang == "en" {
		return a.DescriptionEN
	}
	return a.Description
}

// areaOther is the canonical value of the "other" option; shown as "Other" on /en.
const areaOther = "Lain-lain"

// rfqForm is the submitted form, kept so a failed submit re-renders with the
// visitor's values.
type rfqForm struct {
	Organisation, ContactName, Email, Phone, TrainingArea string
	Participants, PreferredDate, Notes                    string
}

type corporateData struct {
	Areas  []trainingArea
	Other  string
	Form   rfqForm
	Errors map[string]string // field name -> message in the page language
	Sent   bool
	Today  string // YYYY-MM-DD in Kuala Lumpur: the earliest preferred date
}

func (s *Server) corporate(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet, http.MethodHead:
		s.renderCorporate(w, r, http.StatusOK, corporateData{Sent: r.URL.Query().Get("terima-kasih") == "1", Form: prefillRFQ(r.URL.Query())})
	case http.MethodPost:
		s.submitRFQ(w, r)
	default:
		w.Header().Set("Allow", "GET, HEAD, POST")
		http.Error(w, tr(r, "Kaedah tidak dibenarkan", "Method not allowed"), http.StatusMethodNotAllowed)
	}
}

// prefillRFQ reads the training area and participant count that the home page
// badge sends (?training_area=&participants=). Unknown or invalid values are ignored.
func prefillRFQ(q url.Values) (f rfqForm) {
	area := q.Get("training_area")
	for _, a := range trainingAreas {
		if a.Name == area {
			f.TrainingArea = area
		}
	}
	if n, err := strconv.Atoi(q.Get("participants")); err == nil && n >= 1 && n <= 100000 {
		f.Participants = strconv.Itoa(n)
	}
	return f
}

func (s *Server) renderCorporate(w http.ResponseWriter, r *http.Request, status int, d corporateData) {
	d.Areas, d.Other = trainingAreas, areaOther
	d.Today = s.now().In(klZone).Format("2006-01-02")
	s.renderStatus(w, status, "corporate", Page{
		Title: "Corporate Training & RFQ", Description: tr(r, "Mohon program latihan korporat untuk organisasi, jabatan dan agensi. Hantar RFQ dan kami akan menghubungi anda.",
			"Request a corporate training programme for your organisation, department or agency. Send an RFQ and we will get back to you."), Nav: "program", Crumb: "Corporate Training",
		CSS: []string{"corporate"}, Data: d,
	})
}

func (s *Server) submitRFQ(w http.ResponseWriter, r *http.Request) {
	if !s.formAllowed(w, r) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if err := r.ParseForm(); err != nil {
		http.Error(w, tr(r, "Permintaan tidak sah", "Invalid request"), http.StatusBadRequest)
		return
	}
	f := rfqForm{
		Organisation: strings.TrimSpace(r.PostFormValue("organisation")), ContactName: strings.TrimSpace(r.PostFormValue("contact_name")),
		Email: strings.TrimSpace(r.PostFormValue("email")), Phone: strings.TrimSpace(r.PostFormValue("phone")),
		TrainingArea: r.PostFormValue("training_area"), Participants: strings.TrimSpace(r.PostFormValue("participants")),
		PreferredDate: strings.TrimSpace(r.PostFormValue("preferred_date")), Notes: strings.TrimSpace(r.PostFormValue("notes")),
	}
	if s.isBot(r) {
		// Honeypot or timing trap: only bots trip it. Look like a success, save and send nothing.
		http.Redirect(w, r, lp(r, "/corporate-training?terima-kasih=1#rfq"), http.StatusSeeOther)
		return
	}
	errs, participants := f.validate(r, s.now().In(klZone).Format("2006-01-02"))
	if len(errs) > 0 {
		s.renderCorporate(w, r, http.StatusUnprocessableEntity, corporateData{Form: f, Errors: errs})
		return
	}
	if _, err := s.db.Exec(`INSERT INTO rfq_requests (organisation, contact_name, email, phone, training_area, participants, preferred_date, notes)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		f.Organisation, f.ContactName, f.Email, f.Phone, f.TrainingArea, participants, f.PreferredDate, f.Notes); err != nil {
		log.Printf("rfq: save: %v", err)
		s.renderCorporate(w, r, http.StatusInternalServerError, corporateData{Form: f, Errors: map[string]string{
			"form": tr(r, "Maaf, permintaan anda tidak dapat disimpan. Sila cuba lagi atau hubungi kami melalui WhatsApp.",
				"Sorry, we could not save your request. Please try again or contact us on WhatsApp."),
		}})
		return
	}
	s.formSaved(r)
	body := fmt.Sprintf("Permintaan sebut harga (RFQ) baharu\n\nOrganisasi: %s\nNama: %s\nE-mel: %s\nTelefon: %s\nBidang latihan: %s\nPeserta: %d\nTarikh pilihan: %s\n\nCatatan:\n%s\n",
		f.Organisation, f.ContactName, f.Email, f.Phone, f.TrainingArea, participants, f.PreferredDate, f.Notes)
	if err := s.mailer.SendReplyTo(s.config.AdminEmail, f.Email, "RFQ baharu: "+oneLine(f.Organisation), body); err != nil {
		log.Printf("rfq: email: %v", err) // the request is saved; do not fail the visitor
	}
	http.Redirect(w, r, lp(r, "/corporate-training?terima-kasih=1#rfq"), http.StatusSeeOther)
}

// oneLine collapses whitespace (including newlines) so user input is safe in a subject.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// validate returns a message (in the request's language) per invalid field
// (keyed by form field name; today is YYYY-MM-DD) and the parsed participant
// count (0 when left empty).
func (f rfqForm) validate(r *http.Request, today string) (errs map[string]string, participants int) {
	errs = map[string]string{}
	long := func(field, v string, max int) {
		if utf8.RuneCountInString(v) > max {
			errs[field] = fmt.Sprintf(tr(r, "Terlalu panjang (maksimum %d aksara).", "Too long (maximum %d characters)."), max)
		}
	}
	if f.Organisation == "" {
		errs["organisation"] = tr(r, "Sila isi nama organisasi.", "Please enter the organisation name.")
	} else {
		long("organisation", f.Organisation, 200)
	}
	if f.ContactName == "" {
		errs["contact_name"] = tr(r, "Sila isi nama untuk dihubungi.", "Please enter a contact name.")
	} else {
		long("contact_name", f.ContactName, 200)
	}
	if a, err := mail.ParseAddress(f.Email); err != nil || a.Address != f.Email || !strings.Contains(f.Email[strings.LastIndex(f.Email, "@"):], ".") {
		errs["email"] = tr(r, "Sila isi alamat e-mel yang sah.", "Please enter a valid email address.")
	} else {
		long("email", f.Email, 200)
	}
	if !validPhone(f.Phone) {
		errs["phone"] = tr(r, "Sila isi nombor telefon yang sah.", "Please enter a valid phone number.")
	}
	known := f.TrainingArea == areaOther
	for _, a := range trainingAreas {
		known = known || a.Name == f.TrainingArea
	}
	if !known {
		errs["training_area"] = tr(r, "Sila pilih bidang latihan.", "Please choose a training area.")
	}
	if f.Participants != "" {
		n, err := strconv.Atoi(f.Participants)
		if err != nil || n < 1 || n > 100000 {
			errs["participants"] = tr(r, "Bilangan peserta mestilah sekurang-kurangnya 1.", "The number of participants must be 1 or more.")
		}
		participants = n
	}
	if f.PreferredDate != "" {
		if _, err := time.Parse("2006-01-02", f.PreferredDate); err != nil {
			errs["preferred_date"] = tr(r, "Tarikh tidak sah.", "That date is not valid.")
		} else if f.PreferredDate < today {
			errs["preferred_date"] = tr(r, "Tarikh pilihan tidak boleh tarikh yang telah berlalu.", "The preferred date cannot be in the past.")
		}
	}
	if utf8.RuneCountInString(f.Notes) > 2000 {
		errs["notes"] = tr(r, "Catatan terlalu panjang (maksimum 2000 aksara).", "The notes are too long (maximum 2000 characters).")
	}
	return errs, participants
}
