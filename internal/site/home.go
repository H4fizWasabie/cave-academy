package site

import (
	"log"
	"net/http"
)

// homeRoom is one Ask!Jea bot: a numbered "room" (also used by bots.go) with
// who it is for and its first example question. Color is the home page door colour class.
type homeRoom struct {
	Bot
	No       int
	Color    string
	Audience string
	Question string
}

// homeTrainer is a live Cave Trainer card with its colour class.
type homeTrainer struct {
	trainerProfile
	Color string
}

var botAudience = map[string]string{
	"educators":       "Untuk guru",
	"sales-marketing": "Untuk pasukan jualan",
	"hr":              "Untuk pengurus",
	"stres":           "Untuk sesiapa",
}

// homeAudience is the longer audience line on the home page doors.
var homeAudience = map[string]string{
	"educators":       "Untuk guru dan pendidik",
	"sales-marketing": "Untuk jurujual dan pemasar",
	"hr":              "Untuk pengurus dan pengamal HR",
	"stres":           "Untuk sesiapa yang rasa tertekan",
}

// brandColors are the four bot colours (home.css); doors and trainer faces cycle through them.
var brandColors = [...]string{"c-blue", "c-green", "c-violet", "c-pink"}

// homeTrainerMax is how many Cave Trainers the home page band shows.
const homeTrainerMax = 3

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	rooms := make([]homeRoom, len(bots))
	for i, b := range bots {
		rooms[i] = homeRoom{Bot: b, No: i + 1, Color: brandColors[i%len(brandColors)], Audience: homeAudience[b.Slug]}
		if len(b.Examples) > 0 {
			rooms[i].Question = b.Examples[0]
		}
	}
	live, err := s.liveTrainers(homeTrainerMax)
	if err != nil {
		log.Printf("home trainers: %v", err) // the page works without the band
	}
	trainers := make([]homeTrainer, len(live))
	for i, p := range live {
		trainers[i] = homeTrainer{trainerProfile: p, Color: brandColors[i%len(brandColors)]}
	}
	s.render(w, "home", Page{Title: "Utama", Description: "Platform latihan, rangkaian trainer profesional, Ask!Jea dan produk digital untuk membangunkan kompetensi individu, pasukan dan organisasi.", Nav: "home", CSS: []string{"home"},
		Data: map[string]any{"Rooms": rooms, "Areas": trainingAreas, "Trainers": trainers}})
}
