package site

import (
	"log"
	"net/http"
)

// homeRoom is one Ask!Jea bot: a numbered "room" (also used by bots.go) with
// who it is for. Color is the home page card colour class; Big and Small are
// the card's two icon ids in the home.html sprite (without the "h-" prefix).
type homeRoom struct {
	Bot
	No       int
	Color    string
	Big      string
	Small    string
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
	"stres":           "Untuk sesiapa",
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

// homeCard is a bot card's colour class (home.css) and icon pair, by slug.
var homeCard = map[string]struct{ color, big, small string }{
	"educators":       {"c-blue", "cap", "people"},
	"sales-marketing": {"c-green", "target", "chart"},
	"hr":              {"c-sun", "case", "people"},
	"stres":           {"c-violet", "brain", "sprout"},
}

// brandColors are the colours trainer faces on the home page cycle through (home.css).
var brandColors = [...]string{"c-blue", "c-green", "c-violet", "c-pink"}

// homeTrainerMax is how many Cave Trainers the home page band shows.
const homeTrainerMax = 3

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	rooms := make([]homeRoom, len(bots))
	for i, b := range bots {
		c := homeCard[b.Slug]
		rooms[i] = homeRoom{Bot: b, No: i + 1, Color: c.color, Big: c.big, Small: c.small}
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
		Description: tr(r, "Platform latihan, rangkaian trainer profesional, Ask!Jea dan produk digital untuk membangunkan kompetensi individu, pasukan dan organisasi.",
			"A training platform, a network of professional trainers, Ask!Jea and digital products to build the competence of individuals, teams and organisations."), Nav: "home", CSS: []string{"home"},
		Data: map[string]any{"Rooms": rooms, "Areas": trainingAreas, "Trainers": trainers}})
}
