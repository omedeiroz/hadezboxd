package handlers

import (
	"testing"

	"hadezbox/models"
	"hadezbox/services"
)

func TestMarkFilmographyMarksDiaryAndWatchlist(t *testing.T) {
	film := func(id int) services.DirectedFilm {
		return services.DirectedFilm{MovieSummary: services.MovieSummary{ID: id}}
	}
	person := &services.PersonDetails{ID: 1, Name: "Diretora", Films: []services.DirectedFilm{film(1), film(2), film(3), film(4)}}
	r := 4.5
	diary := []models.DiaryEntry{{TmdbID: 1, Rating: &r, Liked: true}, {TmdbID: 3}}
	// O 3 está nos dois (não deveria acontecer): assistido vence.
	watchlist := []models.WatchlistItem{{TmdbID: 2}, {TmdbID: 3}}

	got := markFilmography(person, diary, watchlist)
	if len(got.Films) != 4 || got.Name != "Diretora" {
		t.Fatalf("resposta: %+v", got)
	}
	f := got.Films
	if !f[0].Watched || f[0].Rating == nil || *f[0].Rating != 4.5 || !f[0].Liked || f[0].InWatchlist {
		t.Errorf("filme 1: %+v", f[0])
	}
	if f[1].Watched || !f[1].InWatchlist {
		t.Errorf("filme 2: %+v", f[1])
	}
	if !f[2].Watched || f[2].Rating != nil || f[2].InWatchlist {
		t.Errorf("filme 3: %+v", f[2])
	}
	if f[3].Watched || f[3].InWatchlist {
		t.Errorf("filme 4: %+v", f[3])
	}
}

func TestMarkFilmographyWithoutUser(t *testing.T) {
	person := &services.PersonDetails{Films: []services.DirectedFilm{{MovieSummary: services.MovieSummary{ID: 9}}}}
	got := markFilmography(person, nil, nil)
	if len(got.Films) != 1 || got.Films[0].Watched || got.Films[0].InWatchlist {
		t.Fatalf("%+v", got.Films)
	}
}
