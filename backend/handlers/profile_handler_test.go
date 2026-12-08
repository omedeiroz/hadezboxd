package handlers

import "testing"

func favorites(n int) []favoriteRequest {
	out := make([]favoriteRequest, 0, n)
	for i := 1; i <= n; i++ {
		out = append(out, favoriteRequest{Position: i, TmdbID: 100 + i, Title: "Filme"})
	}
	return out
}

func TestNormalizeProfileAcceptsFiveFavorites(t *testing.T) {
	req := updateProfileRequest{Favorites: favorites(5)}
	if msg := normalizeProfile(&req); msg != "" {
		t.Fatalf("5 favoritos deveriam ser aceitos, veio %q", msg)
	}
}

func TestNormalizeProfileRejectsSixFavorites(t *testing.T) {
	req := updateProfileRequest{Favorites: favorites(6)}
	if msg := normalizeProfile(&req); msg == "" {
		t.Fatal("6 favoritos deveriam ser recusados")
	}
}

func TestNormalizeProfileRejectsPositionSix(t *testing.T) {
	favs := favorites(1)
	favs[0].Position = 6
	req := updateProfileRequest{Favorites: favs}
	if msg := normalizeProfile(&req); msg == "" {
		t.Fatal("a posição 6 não existe")
	}
}

func TestNormalizeProfileRejectsDuplicateFilm(t *testing.T) {
	favs := favorites(2)
	favs[1].TmdbID = favs[0].TmdbID
	req := updateProfileRequest{Favorites: favs}
	if msg := normalizeProfile(&req); msg == "" {
		t.Fatal("o mesmo filme duas vezes deveria ser recusado")
	}
}
