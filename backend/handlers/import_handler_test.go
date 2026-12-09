package handlers

import (
	"testing"

	"hadezbox/services"
)

func details() *services.MovieDetails {
	y, rt := 2010, 148
	return &services.MovieDetails{
		MovieSummary: services.MovieSummary{ID: 27205, Title: "A Origem", OriginalTitle: "Inception",
			ReleaseDate: "2010-07-15", Year: &y, PosterPath: "/p.jpg", Overview: "Sinopse."},
		Genres: []string{"Ação", "Ficção científica"}, Runtime: &rt, Director: "Christopher Nolan",
	}
}

func TestImportEntryUsesTMDBDataAndNothingInvented(t *testing.T) {
	entry, msg := importEntry(details(), commitItem{TmdbID: 27205})
	if msg != "" {
		t.Fatal(msg)
	}
	if entry.Title != "A Origem" || entry.Year == nil || *entry.Year != 2010 || len(entry.Genres) != 2 || entry.Director != "Christopher Nolan" {
		t.Fatalf("metadados do TMDB não foram usados: %+v", entry)
	}
	if entry.WatchedAt != "" || entry.Rating != nil || entry.Liked || entry.Review != "" {
		t.Fatalf("data, nota, curtida e resenha não podem ser inventadas: %+v", entry)
	}
}

func TestImportEntryKeepsRatingAndLikeFromList(t *testing.T) {
	r := 4.5
	entry, msg := importEntry(details(), commitItem{TmdbID: 27205, Rating: &r, Liked: true})
	if msg != "" || entry.Rating == nil || *entry.Rating != 4.5 || !entry.Liked {
		t.Fatalf("nota e curtida da lista deveriam ser mantidas: %+v %s", entry, msg)
	}
	bad := 4.2
	if _, msg := importEntry(details(), commitItem{TmdbID: 27205, Rating: &bad}); msg == "" {
		t.Fatal("nota fora dos incrementos de 0,5 deveria ser recusada")
	}
}

func TestImportEntryToleratesIncompleteMetadata(t *testing.T) {
	d := &services.MovieDetails{MovieSummary: services.MovieSummary{ID: 1, OriginalTitle: "Sem Título em Português"}}
	entry, msg := importEntry(d, commitItem{TmdbID: 1})
	if msg != "" || entry.Title != "Sem Título em Português" || entry.PosterPath != "" || entry.Year != nil || len(entry.Genres) != 0 {
		t.Fatalf("filme sem pôster, ano e gêneros deveria ser aceito com o título original: %+v %s", entry, msg)
	}
}
