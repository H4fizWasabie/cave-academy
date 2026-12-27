package site

import "net/http"

// Digital My Folder: the logged-in participant's portfolio, an overview and
// eleven sections, all empty for now. The owner is only ever the session's
// user: the address carries no user id. The folders row is made with the
// account (db.go).

type folderSection struct{ No, Name string }

// folderSections is the client's fixed structure; names are the same in both languages.
var folderSections = []folderSection{
	{"00", "Pre-Test & Baseline Profile"},
	{"01", "Core Intelligence 1"},
	{"02", "Core Intelligence 2"},
	{"03", "Core Intelligence 3"},
	{"04", "Core Intelligence 4"},
	{"05", "Core Intelligence 5"},
	{"06", "Core Intelligence 6"},
	{"07", "Day 30 Assessment"},
	{"08", "Day 60 Assessment"},
	{"09", "Day 90 Final Assessment"},
	{"10", "Certification & Performance Report"},
}

type folderGroup struct {
	MS, EN   string
	Sections []folderSection
}

var folderGroups = []folderGroup{
	{"Permulaan", "Start", folderSections[0:1]},
	{"Core Intelligence", "Core Intelligence", folderSections[1:7]},
	{"Penilaian 90 hari", "90-day assessments", folderSections[7:10]},
	{"Pensijilan", "Certification", folderSections[10:11]},
}

// folderParts are the five parts of each Core Intelligence section (01-06), {Malay, English}.
var folderParts = [][2]string{
	{"Objektif pembelajaran", "Learning objectives"},
	{"Tugasan praktikal", "Practical tasks"},
	{"Panduan PICO", "PICO guide"},
	{"Bukti pelaksanaan", "Evidence of implementation"},
	{"Rubrik pemarkahan", "Scoring rubric"},
}

// folderView is Page.Data for folder.html.
type folderView struct {
	Name    string
	New     bool // just signed up: show the welcome notice
	Groups  []folderGroup
	Section *folderSection // nil on the overview
	Next    *folderSection // nil on the overview and the last section
	Parts   [][2]string    // only for Core Intelligence sections
}

// folder serves /folder-saya and /folder-saya/{section}.
func (s *Server) folder(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	d := folderView{Groups: folderGroups}
	if no := r.PathValue("section"); no != "" {
		for i := range folderSections {
			if folderSections[i].No != no {
				continue
			}
			d.Section = &folderSections[i]
			if i+1 < len(folderSections) {
				d.Next = &folderSections[i+1]
			}
			if i >= 1 && i <= 6 {
				d.Parts = folderParts
			}
		}
		if d.Section == nil {
			s.notFound(w, r)
			return
		}
	}
	u, ok := s.requireUser(w, r)
	if !ok {
		return
	}
	d.Name = u.Name
	title := tr(r, "Folder Saya", "My Folder")
	p := Page{Title: title, Crumb: title, Nav: "folder", CSS: []string{"folder"}, User: u}
	if d.Section != nil {
		p.Title, p.Crumb = d.Section.Name, d.Section.Name
		p.CrumbParent, p.CrumbParentURL = title, "/folder-saya"
	} else {
		d.New = r.URL.Query().Get("baharu") == "1"
	}
	p.Data = d
	s.render(w, "folder", p)
}
