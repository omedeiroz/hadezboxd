package handlers

import (
	"errors"
	"log"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hadezbox/models"
	"hadezbox/services"
)

// PeopleHandler cuida da busca de diretores e da página de cada um. A página é pública;
// com alguém logado, cada filme vem marcado com o que está no diário e na lista "Quero assistir".
type PeopleHandler struct {
	db   *gorm.DB
	tmdb *services.TMDBService
}

func NewPeopleHandler(db *gorm.DB, tmdb *services.TMDBService) *PeopleHandler {
	return &PeopleHandler{db: db, tmdb: tmdb}
}

// directorFilm é um filme da filmografia com a situação dele para quem está logado.
type directorFilm struct {
	services.DirectedFilm
	Watched     bool     `json:"watched"`
	Rating      *float64 `json:"rating"`
	Liked       bool     `json:"liked"`
	InWatchlist bool     `json:"in_watchlist"`
}

type directorResponse struct {
	services.PersonDetails
	Films []directorFilm `json:"films"`
}

func (h *PeopleHandler) Search(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if query == "" {
		respondError(c, http.StatusBadRequest, "invalid_query", "Digite um nome para pesquisar.")
		return
	}
	if utf8.RuneCountInString(query) > maxQueryLength {
		respondError(c, http.StatusBadRequest, "invalid_query", "A pesquisa é longa demais.")
		return
	}
	result, err := h.tmdb.SearchDirectors(c.Request.Context(), query)
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *PeopleHandler) Director(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	person, err := h.tmdb.Director(c.Request.Context(), id)
	if errors.Is(err, services.ErrNotFound) {
		respondError(c, http.StatusNotFound, "person_not_found", "Diretor não encontrado no TMDB.")
		return
	}
	if err != nil {
		respondTMDBError(c, err)
		return
	}

	var diary []models.DiaryEntry
	var watchlist []models.WatchlistItem
	if user := currentUser(c); user != nil && len(person.Films) > 0 {
		ids := make([]int, 0, len(person.Films))
		for _, f := range person.Films {
			ids = append(ids, f.ID)
		}
		if err := h.db.Select("tmdb_id", "rating", "liked").Where("user_id = ? AND tmdb_id IN ?", user.ID, ids).Find(&diary).Error; err != nil {
			log.Printf("erro ao ler diário para o diretor %d: %v", id, err)
			respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar seu diário.")
			return
		}
		if err := h.db.Select("tmdb_id").Where("user_id = ? AND tmdb_id IN ?", user.ID, ids).Find(&watchlist).Error; err != nil {
			log.Printf("erro ao ler quero assistir para o diretor %d: %v", id, err)
			respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar sua lista.")
			return
		}
	}
	c.JSON(http.StatusOK, markFilmography(person, diary, watchlist))
}

// markFilmography junta a filmografia do TMDB com o diário e a lista de quem está logado.
func markFilmography(person *services.PersonDetails, diary []models.DiaryEntry, watchlist []models.WatchlistItem) directorResponse {
	entries := make(map[int]models.DiaryEntry, len(diary))
	for _, e := range diary {
		entries[e.TmdbID] = e
	}
	wanted := make(map[int]bool, len(watchlist))
	for _, w := range watchlist {
		wanted[w.TmdbID] = true
	}
	films := make([]directorFilm, 0, len(person.Films))
	for _, f := range person.Films {
		film := directorFilm{DirectedFilm: f}
		if e, ok := entries[f.ID]; ok {
			film.Watched, film.Rating, film.Liked = true, e.Rating, e.Liked
		} else {
			film.InWatchlist = wanted[f.ID]
		}
		films = append(films, film)
	}
	return directorResponse{PersonDetails: *person, Films: films}
}
