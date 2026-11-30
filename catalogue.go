package main

import (
	"net/url"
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

// Lien construit l'adresse d'une page en gardant la recherche et les filtres.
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
	v.Set("page", strconv.Itoa(page))
	return "/catalogue?" + v.Encode()
}

var muGenres sync.Mutex
var cacheGenres []Genre
var cacheGenresHeure time.Time

// ListeGenres garde les genres 1 heure en memoire.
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
