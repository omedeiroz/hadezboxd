package handlers

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"hadezbox/services"
)

const maxQueryLength = 200

type MovieHandler struct {
	tmdb *services.TMDBService
}

func NewMovieHandler(tmdb *services.TMDBService) *MovieHandler {
	return &MovieHandler{tmdb: tmdb}
}

func (h *MovieHandler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":          "ok",
		"tmdb_configured": h.tmdb.Configured(),
		"image_base_url":  services.ImageBaseURL,
	})
}

func (h *MovieHandler) Popular(c *gin.Context) {
	page, ok := parsePage(c)
	if !ok {
		return
	}
	result, err := h.tmdb.Popular(c.Request.Context(), page)
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *MovieHandler) Search(c *gin.Context) {
	query := strings.TrimSpace(c.Query("query"))
	if query == "" {
		respondError(c, http.StatusBadRequest, "invalid_query", "Digite um título para pesquisar.")
		return
	}
	if utf8.RuneCountInString(query) > maxQueryLength {
		respondError(c, http.StatusBadRequest, "invalid_query", "A pesquisa é longa demais.")
		return
	}
	page, ok := parsePage(c)
	if !ok {
		return
	}
	result, err := h.tmdb.Search(c.Request.Context(), query, page)
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *MovieHandler) Details(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	result, err := h.tmdb.Details(c.Request.Context(), id)
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// Genres lista os gêneros do TMDB (para "evitar gêneros" no sorteio).
func (h *MovieHandler) Genres(c *gin.Context) {
	result, err := h.tmdb.Genres(c.Request.Context())
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *MovieHandler) Credits(c *gin.Context) {
	id, ok := parsePositiveID(c, "id")
	if !ok {
		return
	}
	result, err := h.tmdb.Credits(c.Request.Context(), id)
	if err != nil {
		respondTMDBError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
