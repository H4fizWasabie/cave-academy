package site

import (
	"net/http"
	"net/url"
	"strings"
)

// waNumber is the client's WhatsApp number in wa.me format.
const waNumber = "60123947200"

// waLink returns a wa.me link that opens a chat with msg prefilled. Spaces
// are %20 (not "+") and every reserved character is escaped.
func waLink(msg string) string {
	return "https://wa.me/" + waNumber + "?text=" + strings.ReplaceAll(url.QueryEscape(msg), "+", "%20")
}

// Product is one digital product. v1 has no checkout, so each product links
// to WhatsApp; the BCL checkout can hook in later by slug.
type Product struct {
	Name          string
	Slug          string
	Category      string // Category.Slug
	Image         string // file name under /static/img/
	Description   string
	DescriptionEN string // the English subtitle shown on /en; Name is a title and stays as it is
}

// Category is one of the three product groups; Type is the short label on each cover.
// Soon marks a shelf whose products are not ready yet: shown as coming soon,
// with a notify-me WhatsApp message instead of an enquiry.
type Category struct {
	Name, Slug, Type, Description, NameEN, DescriptionEN string
	Soon                                                 bool
}

var produkCategories = []Category{
	{"Management Game / Simulasi Pengurusan", "management-game", "Management game",
		"Program simulasi interaktif untuk membangunkan kemahiran pengurusan, kepimpinan, penyelesaian masalah dan membuat keputusan.",
		"Management Game / Management Simulation",
		"Interactive simulation programmes that build management, leadership, problem-solving and decision-making skills.", false},
	{"Workbook & Modul", "workbook", "Workbook",
		"Bahan latihan lengkap, terstruktur dan mudah digunakan untuk program latihan, bengkel dan pembangunan pasukan.",
		"Workbooks & Modules",
		"Complete, well-structured and easy-to-use training materials for training programmes, workshops and team development.", false},
	{"eBook", "ebook", "eBook",
		"Bahan rujukan digital yang padat, praktikal dan relevan dengan keperluan kepimpinan, NLP, AI dan pengurusan organisasi.",
		"eBooks",
		"Concise, practical digital references for leadership, NLP, AI and organisational management.", true},
}

var produkList = []Product{
	{"Leadership 360°", "leadership-360", "ebook", "product-leadership-360.jpg", "Memimpin Manusia, Memacu Prestasi, Mencipta Impak",
		"Leading People, Driving Performance, Creating Impact"},
	{"NLP for Educators", "nlp-for-educators", "ebook", "product-nlp-educators.jpg", "Komunikasi, Motivasi dan Pembangunan Diri Warga Pendidik",
		"Communication, Motivation and Personal Development for Educators"},
	{"AI for Educators", "ai-for-educators", "ebook", "product-ai-educators.jpg", "Penggunaan AI Secara Praktikal, Selamat dan Berkesan",
		"Using AI Practically, Safely and Effectively"},
	{"DISC at Work", "disc-at-work", "workbook", "product-disc.jpg", "Memahami Personaliti, Meningkatkan Komunikasi dan Kerjasama Pasukan",
		"Understanding Personality, Improving Communication and Team Collaboration"},
	{"Strategic Management Game", "strategic-management-game", "management-game", "product-strategic-game.jpg", "Simulasi Pengurusan Strategik dan Operasi Organisasi",
		"A Simulation of Strategic and Operational Management"},
}

// produkItem is the template view of a product: the data plus its WhatsApp link.
type produkItem struct {
	Product
	WA string
}

// produkGroup is one category with the products on its shelf.
type produkGroup struct {
	Category
	Items []produkItem
}

func (s *Server) produk(w http.ResponseWriter, r *http.Request) {
	en := langOf(r) == "en"
	var groups []produkGroup
	for _, c := range produkCategories {
		g := produkGroup{Category: c}
		if en {
			g.Name, g.Description = c.NameEN, c.DescriptionEN
		}
		for _, p := range produkList {
			if p.Category == c.Slug {
				it := produkItem{p, waLink(tr(r, "Salam, saya berminat dengan produk digital "+p.Name+". Boleh saya dapatkan maklumat lanjut?",
					"Hello, I am interested in the digital product "+p.Name+". Could I get more information?"))}
				if c.Soon {
					it.WA = waLink(tr(r, "Salam, tolong maklumkan saya bila eBook "+p.Name+" tersedia.",
						"Hello, please let me know when the eBook "+p.Name+" is available."))
				}
				if en {
					it.Description = p.DescriptionEN
				}
				g.Items = append(g.Items, it)
			}
		}
		groups = append(groups, g)
	}
	s.render(w, "produk", Page{
		Title: tr(r, "Produk Digital", "Digital Products"),
		Description: tr(r, "Management game, workbook, eBook dan bahan latihan digital daripada The Cave Academy untuk pembelajaran berterusan.",
			"Management games, workbooks, eBooks and digital training materials from The Cave Academy for continuous learning."),
		Nav: "produk", Crumb: tr(r, "Produk Digital", "Digital Products"), CSS: []string{"produk"},
		Data: map[string]any{"Groups": groups, "WA": waLink(tr(r, "Salam, saya ingin tahu tentang produk digital The Cave Academy.", "Hello, I would like to know about The Cave Academy digital products."))},
	})
}
