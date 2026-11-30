package main

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Filtres struct {
	Q         string
	Genre     int
	NoteMin   float64
	NoteTexte string
	Tri       string
	ParPage   int
}

var trisValides = map[string]bool{
	"":          true,
	"note_desc": true,
	"note_asc":  true,
	"date_desc": true,
	"date_asc":  true,
	"titre":     true,
}

func aGenre(f Film, genre int) bool {
	for _, g := range f.Genre_ids {
		if g == genre {
			return true
		}
	}
	return false
}

// Filtrer applique la recherche et les filtres. Les filtres se combinent.
func Filtrer(films []Film, f Filtres) []Film {
	var res []Film
	q := strings.ToLower(strings.TrimSpace(f.Q))
	for _, film := range films {
		if q != "" {
			titre := strings.ToLower(film.Title)
			original := strings.ToLower(film.Original_title)
			if !strings.Contains(titre, q) && !strings.Contains(original, q) {
				continue
			}
		}
		if f.Genre != 0 && !aGenre(film, f.Genre) {
			continue
		}
		if film.Vote_average < f.NoteMin {
			continue
		}
		res = append(res, film)
	}
	return res
}

// Trier trie la liste (qui est une copie, le cache n'est pas touche).
func Trier(films []Film, tri string) {
	switch tri {
	case "note_desc":
		sort.SliceStable(films, func(i, j int) bool {
			return films[i].Vote_average > films[j].Vote_average
		})
	case "note_asc":
		sort.SliceStable(films, func(i, j int) bool {
			return films[i].Vote_average < films[j].Vote_average
		})
	case "date_desc":
		sort.SliceStable(films, func(i, j int) bool {
			return films[i].Release_date > films[j].Release_date
		})
	case "date_asc":
		sort.SliceStable(films, func(i, j int) bool {
			return films[i].Release_date < films[j].Release_date
		})
	case "titre":
		sort.SliceStable(films, func(i, j int) bool {
			return strings.ToLower(films[i].Title) < strings.ToLower(films[j].Title)
		})
	}
}

// Lien construit l'adresse d'une page en gardant recherche, filtres, tri et nombre par page.
func (f Filtres) Lien(page int) string {
	v := url.Values{}
	if f.Q != "" {
		v.Set("q", f.Q)
	}
	if f.Genre != 0 {
		v.Set("genre", strconv.Itoa(f.Genre))
	}
	if f.NoteTexte != "" {
		v.Set("note_min", f.NoteTexte)
	}
	if f.Tri != "" {
		v.Set("tri", f.Tri)
	}
	v.Set("par_page", strconv.Itoa(f.ParPage))
	v.Set("page", strconv.Itoa(page))
	return "/catalogue?" + v.Encode()
}

var muGenres sync.Mutex
var cacheGenres []Genre
var cacheGenresHeure time.Time

// ListeGenresCatalogue garde les genres 1 heure en memoire.
func ListeGenres() []Genre {
	muGenres.Lock()
	defer muGenres.Unlock()

	if len(cacheGenres) > 0 && time.Since(cacheGenresHeure) < time.Hour {
		return cacheGenres
	}
	g, err := Genres()
	if err != nil {
		return cacheGenres
	}
	cacheGenres = g
	cacheGenresHeure = time.Now()
	return g
}
