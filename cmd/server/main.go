package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	// récupère le chemin absolu du dossier courant
	rootDir, err := os.Getwd()
	if err != nil {
		http.Error(w, "Impossible de trouver le dossier racine", http.StatusInternalServerError)
		return
	}

	// construit le chemin vers le template
	templatePath := filepath.Join(rootDir, "web", "template", "index.html")

	tmpl := template.Must(template.ParseFiles(templatePath))
	tmpl.Execute(w, nil)
}

func main() {
	// Serveur pour static files
	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", HomeHandler)

	log.Println("Server started at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
