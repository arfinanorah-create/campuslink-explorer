package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var tpl = template.Must(template.ParseGlob("templates/*.html"))

const parPageDefaut = 20

type PageData struct {
	Titre         string
	Films         []Film
	Film          FilmDetail
	Code          int
	Message       string
	Page          int
	TotalPages    int
	NbResultats   int
	LienPrec      string
	LienSuiv      string
	Q             string
	GenreChoisi   int
	NoteMin       string
	Genres        []Genre
	Tri           string
	ParPage       int
	Similaires    []Film
	SimilairesErr bool
	Graphique     template.HTML
	Stats         Stats
	StatsOK       bool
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
	data := PageData{Titre: "Accueil"}
	films, err := Films()
	if err != nil {
		log.Println("erreur API :", err)
	} else {
		data.Stats = Statistiques(films)
		data.StatsOK = true
	}
	render(w, "accueil.html", 200, data)
}

func apropos(w http.ResponseWriter, req *http.Request) {
	render(w, "apropos.html", 200, PageData{Titre: "À propos"})
}

func catalogue(w http.ResponseWriter, req *http.Request) {
	query := req.URL.Query()

	page := 1
	texte := query.Get("page")
	if texte != "" {
		n, err := strconv.Atoi(texte)
		if err != nil || n < 1 {
			erreur(w, 400, "Numero de page invalide.")
			return
		}
		page = n
	}

	var f Filtres
	f.Q = strings.TrimSpace(query.Get("q"))
	if len(f.Q) > 100 {
		erreur(w, 400, "Recherche trop longue.")
		return
	}

	texte = query.Get("genre")
	if texte != "" {
		g, err := strconv.Atoi(texte)
		if err != nil || g < 0 {
			erreur(w, 400, "Genre invalide.")
			return
		}
		f.Genre = g
	}

	texte = strings.TrimSpace(query.Get("note_min"))
	if texte != "" {
		n, err := strconv.ParseFloat(texte, 64)
		if err != nil || n < 0 || n > 10 {
			erreur(w, 400, "La note minimale doit etre un nombre entre 0 et 10.")
			return
		}
		f.NoteMin = n
		f.NoteTexte = texte
	}

	f.Tri = query.Get("tri")
	if !trisValides[f.Tri] {
		erreur(w, 400, "Ordre de tri invalide.")
		return
	}

	f.ParPage = parPageDefaut
	texte = query.Get("par_page")
	if texte != "" {
		n, err := strconv.Atoi(texte)
		if err != nil || (n != 10 && n != 20 && n != 30) {
			erreur(w, 400, "Le nombre par page doit etre 10, 20 ou 30.")
			return
		}
		f.ParPage = n
	}

	films, err := Films()
	if err != nil {
		log.Println("erreur API :", err)
		erreur(w, 502, "Le service de films ne repond pas pour le moment.")
		return
	}

	resultats := Filtrer(films, f)
	Trier(resultats, f.Tri)

	total := (len(resultats) + f.ParPage - 1) / f.ParPage
	if total == 0 {
		total = 1
	}
	if page > total {
		erreur(w, 404, "Cette page du catalogue n'existe pas.")
		return
	}

	debut := (page - 1) * f.ParPage
	fin := debut + f.ParPage
	if fin > len(resultats) {
		fin = len(resultats)
	}

	genres := ListeGenres()

	data := PageData{
		Titre:       "Catalogue",
		Films:       resultats[debut:fin],
		Page:        page,
		TotalPages:  total,
		NbResultats: len(resultats),
		Q:           f.Q,
		GenreChoisi: f.Genre,
		NoteMin:     f.NoteTexte,
		Genres:      genres,
		Tri:         f.Tri,
		ParPage:     f.ParPage,
		Graphique:   GraphiqueGenres(resultats, genres),
	}
	if page > 1 {
		data.LienPrec = f.Lien(page - 1)
	}
	if page < total {
		data.LienSuiv = f.Lien(page + 1)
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

	similaires, errSim := Similaires(id)
	if errSim != nil {
		log.Println("erreur API similaires :", errSim)
	}

	render(w, "fiche.html", 200, PageData{
		Titre:         d.Title,
		Film:          d,
		Similaires:    similaires,
		SimilairesErr: errSim != nil,
	})
}

// securise rattrape toute panique : une requete ne peut pas arreter le serveur.
func securise(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Println("panique rattrapee :", rec)
				erreur(w, 500, "Une erreur interne est survenue.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", accueil)
	mux.HandleFunc("/catalogue", catalogue)
	mux.HandleFunc("/film", fiche)
	mux.HandleFunc("/apropos", apropos)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           securise(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      40 * time.Second,
	}

	log.Println("Serveur lance sur http://localhost:" + port + "/")
	log.Fatal(srv.ListenAndServe())
}
