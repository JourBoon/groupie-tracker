package main

import (
	"sort"
	"strconv"
	"strings"
)

// formatLocation formate un nom de lieu (ex: "california-usa" -> "California, USA")
func formatLocation(location string) string {
	parts := strings.Split(location, "-")
	formatted := make([]string, len(parts))
	for i, part := range parts {
		words := strings.Split(part, "_")
		for j, word := range words {
			if len(word) > 0 {
				words[j] = strings.ToUpper(word[:1]) + word[1:]
			}
		}
		formatted[i] = strings.Join(words, " ")
	}
	return strings.Join(formatted, ", ")
}

// formatDate formate une date (ex: "19-10-2019" -> "19 Oct 2019")
func formatDate(dateStr string) string {
	cleaned := strings.Replace(dateStr, "*", "", -1)
	parts := strings.Split(cleaned, "-")
	if len(parts) != 3 {
		return dateStr
	}
	months := []string{"Jan", "Fév", "Mar", "Avr", "Mai", "Juin", "Juil", "Août", "Sep", "Oct", "Nov", "Déc"}
	month, _ := strconv.Atoi(parts[1])
	if month < 1 || month > 12 {
		return dateStr
	}
	return parts[0] + " " + months[month-1] + " " + parts[2]
}

// sortArtists trie les artistes d'apres le type de tri demandé
func sortArtists(artists []Artist, sortType string) {
	switch sortType {
	case "alpha-asc":
		sort.Slice(artists, func(i, j int) bool {
			return artists[i].Name < artists[j].Name
		})
	case "alpha-desc":
		sort.Slice(artists, func(i, j int) bool {
			return artists[i].Name > artists[j].Name
		})
	case "creation-asc":
		sort.Slice(artists, func(i, j int) bool {
			return artists[i].CreationDate < artists[j].CreationDate
		})
	case "creation-desc":
		sort.Slice(artists, func(i, j int) bool {
			return artists[i].CreationDate > artists[j].CreationDate
		})
	}
}

// filtre les artistes d'apres une requête de recherche
func filterArtists(artists []Artist, query string) []Artist {
	if query == "" {
		return artists
	}

	filtered := []Artist{}
	queryLower := strings.ToLower(query)

	for _, artist := range artists {
		// Recherche dans le nom
		if strings.Contains(strings.ToLower(artist.Name), queryLower) {
			filtered = append(filtered, artist)
			continue
		}
		// Recherche dans les membres
		for _, member := range artist.Members {
			if strings.Contains(strings.ToLower(member), queryLower) {
				filtered = append(filtered, artist)
				break
			}
		}
	}

	return filtered
}
