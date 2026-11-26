package main

import (
	"html/template"
	"log"
	"net/http"
)

var tpl = template.Must(template.ParseGlob("templates/*.html"))

type PageData struct {
	Titre   string
	Films   []Film
	Code    int
	Message string
}

func render(w http.ResponseWriter, name string, status int, data PageData) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	err := tpl.ExecuteTemplate(w, name, data)
	if err != nil {
		log.Println("erreur de template :", err)
	}
}

func erreur(w http.ResponseWriter, status int, message string) {
	render(w, "erreur.html", status, PageData{Titre: "Erreur", Code: status, Message: message})
}

func accueil(w http.ResponseWriter, req *http.Request) {
	if req.URL.Path != "/" {
		erreur(w, 404, "Cette page n'existe pas.")
		return
	}
	render(w, "accueil.html", 200, PageData{Titre: "Accueil"})
}

func catalogue(w http.ResponseWriter, req *http.Request) {
	films, err := TopRated(1)
	if err != nil {
		log.Println("erreur API :", err)
		erreur(w, 502, "Le service de films ne repond pas pour le moment.")
		return
	}
	render(w, "catalogue.html", 200, PageData{Titre: "Catalogue", Films: films})
}

func main() {
	http.HandleFunc("/", accueil)
	http.HandleFunc("/catalogue", catalogue)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Serveur lance sur http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
