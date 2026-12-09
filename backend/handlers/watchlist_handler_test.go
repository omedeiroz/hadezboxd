package handlers

import (
	"strings"
	"testing"
)

func TestNormalizeWatchlistTrimsAndAccepts(t *testing.T) {
	req := watchlistRequest{TmdbID: 603, Title: "  Matrix ", OriginalTitle: " The Matrix ", ReleaseDate: " 1999-03-31 ", PosterPath: " /p.jpg "}
	if msg := normalizeWatchlist(&req); msg != "" {
		t.Fatalf("pedido válido recusado: %s", msg)
	}
	if req.Title != "Matrix" || req.OriginalTitle != "The Matrix" || req.ReleaseDate != "1999-03-31" || req.PosterPath != "/p.jpg" {
		t.Fatalf("campos não foram limpos: %+v", req)
	}
	empty := watchlistRequest{TmdbID: 1, Title: "Sem data"}
	if msg := normalizeWatchlist(&empty); msg != "" {
		t.Fatalf("data de lançamento é opcional, veio: %s", msg)
	}
}

func TestNormalizeWatchlistRejectsBadInput(t *testing.T) {
	cases := map[string]watchlistRequest{
		"sem ID":        {Title: "Matrix"},
		"ID negativo":   {TmdbID: -1, Title: "Matrix"},
		"sem título":    {TmdbID: 603, Title: "   "},
		"título enorme": {TmdbID: 603, Title: strings.Repeat("a", maxTitleLength+1)},
		"data inválida": {TmdbID: 603, Title: "Matrix", ReleaseDate: "31/03/1999"},
		"pôster enorme": {TmdbID: 603, Title: "Matrix", PosterPath: "/" + strings.Repeat("a", maxPathLength)},
	}
	for name, req := range cases {
		if msg := normalizeWatchlist(&req); msg == "" {
			t.Errorf("%s: deveria ser recusado", name)
		}
	}
}
