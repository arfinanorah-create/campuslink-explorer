package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

var tpl = template.Must(template.ParseGlob("templates/*.html"))

const parPage = 20

type PageData struct {
	Titre      string
	Films      []Film
	Film       FilmDetail
	Code       int
	Message    string
	Page       int
	PagePrec   int
	PageSuiv   int
	TotalPages int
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
	page := 1
	texte := req.URL.Query().Get("page")
	if texte != "" {
		n, err := strconv.Atoi(texte)
		if err != nil || n < 1 {
			erreur(w, 400, "Numero de page invalide.")
			return
		}
		page = n
	}

	films, err := Films()
	if err != nil {
		log.Println("erreur API :", err)
		erreur(w, 502, "Le service de films ne repond pas pour le moment.")
		return
	}

	total := (len(films) + parPage - 1) / parPage
	if page > total {
		erreur(w, 404, "Cette page du catalogue n'existe pas.")
		return
	}

	debut := (page - 1) * parPage
	fin := debut + parPage
	if fin > len(films) {
		fin = len(films)
	}

	data := PageData{
		Titre:      "Catalogue",
		Films:      films[debut:fin],
		Page:       page,
		TotalPages: total,
	}
	if page > 1 {
		data.PagePrec = page - 1
	}
	if page < total {
		data.PageSuiv = page + 1
	}
	render(w, "catalogue.html", 200, data)
}

func fiche(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.Atoi(req.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		erreur(w, 400, "Identifiant de film invalide.")
		return
	}
	d, err := Detail(id)
	if err != nil {
		log.Println("erreur API :", err)
		if strings.Contains(err.Error(), "404") {
			erreur(w, 404, "Ce film n'existe pas.")
		} else {
			erreur(w, 502, "Le service de films ne repond pas pour le moment.")
		}
		return
	}
	render(w, "fiche.html", 200, PageData{Titre: d.Title, Film: d})
}

func main() {
	http.HandleFunc("/", accueil)
	http.HandleFunc("/catalogue", catalogue)
	http.HandleFunc("/film", fiche)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Serveur lance sur http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
