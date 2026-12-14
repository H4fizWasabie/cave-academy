package site

import (
	"log"
	"net/http"
)

// homeRoom is one Ask!Jea bot: a numbered "room" (also used by bots.go) with
// who it is for. Color is the home page card colour class.
type homeRoom struct {
	Bot
	No       int
	Color    string
	Audience string
}

// homeTrainer is a live Cave Trainer card with its colour class.
type homeTrainer struct {
	trainerProfile
	Color string
}

var botAudience = map[string]string{
	"educators":       "Untuk pendidik dan ibu bapa",
	"sales-marketing": "Untuk pasukan jualan",
	"hr":              "Untuk pemimpin dan pengurus",
	"stres":           "Untuk sesiapa sahaja",
}

var botAudienceEN = map[string]string{
	"educators":       "For educators and parents",
	"sales-marketing": "For sales teams",
	"hr":              "For leaders and managers",
	"stres":           "For everyone",
}

// audienceOf is the "who is it for" line of the bot slug in the request's language.
func audienceOf(r *http.Request, slug string) string {
	return tr(r, botAudience[slug], botAudienceEN[slug])
}

// homeCard is a bot card's colour class (home.css), by slug.
var homeCard = map[string]string{
	"educators":       "c-blue",
	"sales-marketing": "c-green",
	"hr":              "c-sun",
	"stres":           "c-violet",
}

// brandColors are the colours trainer faces on the home page cycle through (home.css).
var brandColors = [...]string{"c-blue", "c-green", "c-violet", "c-pink"}

// homeTrainerMax is how many Cave Trainers the home page band shows.
const homeTrainerMax = 3

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	rooms := make([]homeRoom, len(bots))
	for i, b := range bots {
		rooms[i] = homeRoom{Bot: b, No: i + 1, Color: homeCard[b.Slug]}
	}
	live, err := s.liveTrainers(homeTrainerMax)
	if err != nil {
		log.Printf("home trainers: %v", err) // the page works without the band
	}
	trainers := make([]homeTrainer, len(live))
	for i, p := range live {
		trainers[i] = homeTrainer{trainerProfile: p, Color: brandColors[i%len(brandColors)]}
	}
	s.render(w, "home", Page{Title: tr(r, "Utama", "Home"),
		Description: tr(r, "Platform latihan, rangkaian jurulatih profesional, Ask!Jea dan produk digital untuk membangunkan kompetensi individu, pasukan dan organisasi.",
			"A training platform, a network of professional trainers, Ask!Jea and digital products to build the competence of individuals, teams and organisations."), Nav: "home", CSS: []string{"home"},
		Data: map[string]any{"Rooms": rooms, "Areas": trainingAreas, "Trainers": trainers}})
}
