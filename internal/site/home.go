package site

import "net/http"

// homeRoom is one Ask!Jea bot on the home page: a numbered "room" with its first
// example question and who it is for.
type homeRoom struct {
	Bot
	No       int
	Audience string
	Question string
}

var botAudience = map[string]string{
	"educators":       "Untuk guru",
	"sales-marketing": "Untuk pasukan jualan",
	"hr":              "Untuk pengurus",
	"stres":           "Untuk sesiapa",
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	rooms := make([]homeRoom, len(bots))
	for i, b := range bots {
		rooms[i] = homeRoom{Bot: b, No: i + 1, Audience: botAudience[b.Slug]}
		if len(b.Examples) > 0 {
			rooms[i].Question = b.Examples[0]
		}
	}
	s.render(w, "home", Page{Title: "Utama", Description: "Platform latihan, rangkaian trainer profesional, Ask!Jea dan produk digital untuk membangunkan kompetensi individu, pasukan dan organisasi.", Nav: "home", CSS: []string{"home"},
		Data: map[string]any{"Rooms": rooms, "Areas": trainingAreas, "Products": produkList}})
}
