package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

const baseURL = "https://api.themoviedb.org/3"

// Nombre de pages de 20 films a recuperer chez TMDB.
const nbPages = 5

var client = &http.Client{Timeout: 5 * time.Second}

type Film struct {
	Id             int
	Title          string
	Original_title string
	Release_date   string
	Vote_average   float64
	Genre_ids      []int
	Poster_path    string
	Overview       string
}

type pageFilms struct {
	Page    int
	Results []Film
}

type Genre struct {
	Id   int
	Name string
}

type genreList struct {
	Genres []Genre
}

type FilmDetail struct {
	Id           int
	Title        string
	Release_date string
	Vote_average float64
	Poster_path  string
	Overview     string
	Runtime      int
	Tagline      string
	Genres       []Genre
}

func get(path string, dest any) error {
	token := os.Getenv("TMDB_TOKEN")
	if token == "" {
		return fmt.Errorf("variable TMDB_TOKEN manquante")
	}

	req, err := http.NewRequest("GET", baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("TMDB a repondu %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func Detail(id int) (FilmDetail, error) {
	var d FilmDetail
	path := fmt.Sprintf("/movie/%d?language=fr-FR", id)
	err := get(path, &d)
	return d, err
}

func Genres() ([]Genre, error) {
	var g genreList
	err := get("/genre/movie/list?language=fr-FR", &g)
	if err != nil {
		return nil, err
	}
	return g.Genres, nil
}

// Similaires recupere les films similaires (route /movie/{id}/similar).
// On en garde 6 au maximum pour la fiche.
func Similaires(id int) ([]Film, error) {
	var page pageFilms
	path := fmt.Sprintf("/movie/%d/similar?language=fr-FR", id)
	if err := get(path, &page); err != nil {
		return nil, err
	}
	if len(page.Results) > 6 {
		page.Results = page.Results[:6]
	}
	return page.Results, nil
}

var mu sync.Mutex
var cacheFilms []Film
var cacheTime time.Time

// Films recupere plusieurs pages de films et les garde 10 minutes en memoire.
func Films() ([]Film, error) {
	mu.Lock()
	defer mu.Unlock()

	if len(cacheFilms) > 0 && time.Since(cacheTime) < 10*time.Minute {
		return cacheFilms, nil
	}

	var tous []Film
	for p := 1; p <= nbPages; p++ {
		var page pageFilms
		path := fmt.Sprintf("/movie/top_rated?language=fr-FR&page=%d", p)
		err := get(path, &page)
		if err != nil {
			return nil, err
		}
		tous = append(tous, page.Results...)
	}
	cacheFilms = tous
	cacheTime = time.Now()
	return tous, nil
}
