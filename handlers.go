package main

import (
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
)

var templates *template.Template

func init() {
	funcMap := template.FuncMap{
		"subtract": func(a, b int) int { return a - b },
	}
	templates = template.Must(template.New("").Funcs(funcMap).ParseGlob("templates/*.html"))
}

// Gère la page d'accueil
func indexHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Récupérer les artistes
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Erreur lors de la récupération des artistes", http.StatusInternalServerError)
		log.Println("Erreur getArtists:", err)
		return
	}

	// Récupérer les paramètres de requête
	query := r.URL.Query().Get("search")
	sortType := r.URL.Query().Get("sort")

	// Filtre par recherche
	artists = filterArtists(artists, query)

	// gestion du Tri
	if sortType != "" {
		sortArtists(artists, sortType)
	}

	// les données pour la template
	data := IndexPage{
		Artists:    artists,
		Query:      query,
		Sort:       sortType,
		TotalCount: len(artists),
	}

	// Render la template
	err = templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		http.Error(w, "Erreur de template", http.StatusInternalServerError)
		log.Println("Erreur template:", err)
	}
}

// Gère la page de détail d'un artiste
func artistHandler(w http.ResponseWriter, r *http.Request) {
	// Récupérer et valider l'ID
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID invalide", http.StatusBadRequest)
		return
	}

	// Récupérer tous les artistes
	artists, err := getArtists()
	if err != nil {
		http.Error(w, "Erreur lors de la récupération des artistes", http.StatusInternalServerError)
		log.Println("Erreur getArtists:", err)
		return
	}

	// Trouver l'artiste correspondant
	var artist *Artist
	for _, a := range artists {
		if a.ID == id {
			artist = &a
			break
		}
	}

	if artist == nil {
		http.NotFound(w, r)
		return
	}

	// Récupérer les relations (concerts)
	relations, err := getRelations()
	if err != nil {
		http.Error(w, "Erreur lors de la récupération des relations", http.StatusInternalServerError)
		log.Println("Erreur getRelations:", err)
		return
	}

	// liste des concerts
	var concerts []Concert
	for _, rel := range relations.Index {
		if rel.ID == id {
			for location, dates := range rel.DatesLocations {
				formattedDates := make([]string, len(dates))
				for i, d := range dates {
					formattedDates[i] = formatDate(d)
				}
				concerts = append(concerts, Concert{
					Location: formatLocation(location),
					Dates:    formattedDates,
					Count:    len(dates),
				})
			}
			break
		}
	}

	// Trier les concerts par lieu
	sort.Slice(concerts, func(i, j int) bool {
		return concerts[i].Location < concerts[j].Location
	})

	// les données pour la template
	data := ArtistDetail{
		Artist:   *artist,
		Concerts: concerts,
	}

	// Render la template
	err = templates.ExecuteTemplate(w, "artist.html", data)
	if err != nil {
		http.Error(w, "Erreur de template", http.StatusInternalServerError)
		log.Println("Erreur template:", err)
	}
}
