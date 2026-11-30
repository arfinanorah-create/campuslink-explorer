package main

import (
	"fmt"
	"html"
	"html/template"
	"sort"
	"strings"
)

type barre struct {
	Nom string
	N   int
}

// GraphiqueGenres construit un graphique en barres SVG : nombre de films par genre.
// Le texte des genres est echappe, le SVG est genere uniquement par le serveur.
func GraphiqueGenres(films []Film, genres []Genre) template.HTML {
	noms := map[int]string{}
	for _, g := range genres {
		noms[g.Id] = g.Name
	}

	compte := map[int]int{}
	for _, f := range films {
		for _, id := range f.Genre_ids {
			compte[id]++
		}
	}

	var barres []barre
	for id, n := range compte {
		nom := noms[id]
		if nom == "" {
			nom = fmt.Sprintf("Genre %d", id)
		}
		barres = append(barres, barre{nom, n})
	}
	if len(barres) == 0 {
		return template.HTML("<p>Pas de données pour le graphique.</p>")
	}

	sort.Slice(barres, func(i, j int) bool {
		if barres[i].N != barres[j].N {
			return barres[i].N > barres[j].N
		}
		return barres[i].Nom < barres[j].Nom
	})
	if len(barres) > 8 {
		barres = barres[:8]
	}

	maxN := barres[0].N
	const largeurMax = 300.0
	const haut = 28

	var b strings.Builder
	fmt.Fprintf(&b, `<svg class="graphique" viewBox="0 0 560 %d" role="img" aria-label="Nombre de films par genre">`, len(barres)*haut+10)
	for i, br := range barres {
		y := i*haut + 6
		w := float64(br.N) / float64(maxN) * largeurMax
		fmt.Fprintf(&b, `<text x="130" y="%d" text-anchor="end" fill="currentColor" font-size="13">%s</text>`, y+15, html.EscapeString(br.Nom))
		fmt.Fprintf(&b, `<rect x="138" y="%d" width="%.0f" height="20" rx="3"></rect>`, y, w)
		fmt.Fprintf(&b, `<text x="%.0f" y="%d" fill="currentColor" font-size="13">%d</text>`, 138+w+6, y+15, br.N)
	}
	b.WriteString("</svg>")
	return template.HTML(b.String())
}

// Stats : les chiffres de la page d'accueil.
type Stats struct {
	NbFilms     int
	NoteMoyenne float64
	PlusRecent  string
	DateRecent  string
}

func Statistiques(films []Film) Stats {
	var s Stats
	s.NbFilms = len(films)
	if len(films) == 0 {
		return s
	}
	total := 0.0
	for _, f := range films {
		total += f.Vote_average
		// les dates sont au format AAAA-MM-JJ : la comparaison de texte suffit
		if f.Release_date > s.DateRecent {
			s.DateRecent = f.Release_date
			s.PlusRecent = f.Title
		}
	}
	s.NoteMoyenne = total / float64(len(films))
	return s
}
