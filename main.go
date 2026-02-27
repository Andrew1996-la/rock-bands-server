package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Artist struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Born  string   `json:"born"`
	Genre string   `json:"genre"`
	Songs []string `json:"songs"`
}

var artists = map[string]Artist{
	"1": {
		ID:    "1",
		Name:  "30 Seconds To Mars",
		Born:  "1998",
		Genre: "alternative",
		Songs: []string{
			"The Kill",
			"A Beautiful Lie",
			"Attack",
			"Live Like A Dream",
		},
	},
	"2": {
		ID:    "2",
		Name:  "Garbage",
		Born:  "1994",
		Genre: "alternative",
		Songs: []string{
			"Queer",
			"Shut Your Mouth",
			"Cup of Coffee",
			"Til the Day I Die",
		},
	},
}

func getArtists(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// сериализация данных (заворачиваем в json)
	json.NewEncoder(w).Encode(artists)
}

func postArtists(w http.ResponseWriter, r *http.Request) {
	var artist Artist

	// json в струтуру
	err := json.NewDecoder(r.Body).Decode(&artist)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	artist.ID = fmt.Sprintf("%d", len(artists)+1)

	if artist.Name == "" {
		http.Error(w, "artist name is required", http.StatusBadRequest)
		return
	}

	artists[artist.ID] = artist

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// структуру в json
	json.NewEncoder(w).Encode(artist)
}

func getArtistByID(w http.ResponseWriter, r *http.Request) {
	artistID := chi.URLParam(r, "id")

	artist, ok := artists[artistID]
	if !ok {
		http.Error(w, "artist not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(artist)
}

func main() {
	// создаем роутер
	server := chi.NewRouter()

	// регистрация эндпоинтов
	server.Get("/artists", getArtists)
	server.Post("/artists", postArtists)
	server.Get("/artists/{id}", getArtistByID)

	if err := http.ListenAndServe(":8080", server); err != nil {
		fmt.Printf("Error starting server: %v\n", err.Error())
		return
	}
}
