package main

// Artist représente un artiste ou groupe
type Artist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
}

// Relation représente la relation entre dates et lieux
type Relation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

// RelationsData contient toutes les relations
type RelationsData struct {
	Index []Relation `json:"index"`
}

// Concert représente un concert avec lieu et dates
type Concert struct {
	Location string
	Dates    []string
	Count    int
}

// ArtistDetail contient les détails complets d'un artiste
type ArtistDetail struct {
	Artist   Artist
	Concerts []Concert
}

// IndexPage contient les données pour la page d'accueil
type IndexPage struct {
	Artists    []Artist
	Query      string
	Sort       string
	TotalCount int
}
