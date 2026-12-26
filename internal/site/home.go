package site

import (
	"log"
	"net/http"
)

// homeTrainer is a live Cave Trainer card with its colour class.
type homeTrainer struct {
	trainerProfile
	Color string
}

// brandColors are the colours trainer faces on the home page cycle through (home.css).
var brandColors = [...]string{"c-blue", "c-green", "c-violet", "c-pink"}

// homeTrainerMax is how many Cave Trainers the home page band shows.
const homeTrainerMax = 3

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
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
		Data: map[string]any{"Areas": trainingAreas, "Trainers": trainers}})
}
