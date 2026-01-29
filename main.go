package main

import (
	"log"
	"net/http"
)

const serverPort = ":8080"

func main() {
	// Configuration des routes
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/artist", artistHandler)

	// Servir les fichiers CSS statiques
	http.Handle("/css/", http.StripPrefix("/css/", http.FileServer(http.Dir("./static/css"))))

	// Démarrer le serveur
	log.Printf("🎵 Serveur Groupie Tracker démarré sur http://localhost%s", serverPort)
	if err := http.ListenAndServe(serverPort, nil); err != nil {
		log.Fatal("Erreur serveur:", err)
	}
}
