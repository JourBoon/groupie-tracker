package main

import (
	"encoding/json"
	"io"
	"net/http"
)

const baseAPIURL = "https://groupietrackers.herokuapp.com/api"

// récupère les données depuis une URL de l'API
func fetchAPI(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

// récupère tous les artistes depuis l'API
func getArtists() ([]Artist, error) {
	data, err := fetchAPI(baseAPIURL + "/artists")
	if err != nil {
		return nil, err
	}
	var artists []Artist
	err = json.Unmarshal(data, &artists)
	return artists, err
}

// récupère toutes les relations depuis l'API
func getRelations() (*RelationsData, error) {
	data, err := fetchAPI(baseAPIURL + "/relation")
	if err != nil {
		return nil, err
	}
	var relations RelationsData
	err = json.Unmarshal(data, &relations)
	return &relations, err
}
