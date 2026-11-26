package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

const baseURL = "https://api.themoviedb.org/3"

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

type pageTopRated struct {
	Page    int
	Results []Film
}

type Genre struct {
	Id   int
	Name string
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

func TopRated(page int) ([]Film, error) {
	var p pageTopRated
	path := fmt.Sprintf("/movie/top_rated?language=fr-FR&page=%d", page)
	err := get(path, &p)
	if err != nil {
		return nil, err
	}
	return p.Results, nil
}

func Detail(id int) (FilmDetail, error) {
	var d FilmDetail
	path := fmt.Sprintf("/movie/%d?language=fr-FR", id)
	err := get(path, &d)
	return d, err
}
