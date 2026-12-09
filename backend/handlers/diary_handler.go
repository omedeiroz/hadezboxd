package handlers

import (
	"log"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hadezbox/models"
)

const (
	dateLayout        = "2006-01-02"
	maxTitleLength    = 300
	maxTextLength     = 5000
	maxReviewLength   = 20000
	maxGenres         = 20
	maxGenreLength    = 60
	maxPathLength     = 300
	maxDirectorLength = 500
)

type DiaryHandler struct {
	db *gorm.DB
}

func NewDiaryHandler(db *gorm.DB) *DiaryHandler {
	return &DiaryHandler{db: db}
}

type diaryRequest struct {
	TmdbID        int      `json:"tmdb_id"`
	Title         string   `json:"title"`
	OriginalTitle string   `json:"original_title"`
	ReleaseDate   string   `json:"release_date"`
	PosterPath    string   `json:"poster_path"`
	BackdropPath  string   `json:"backdrop_path"`
	Overview      string   `json:"overview"`
	Director      string   `json:"director"`
	Genres        []string `json:"genres"`
	Runtime       *int     `json:"runtime"`
	Rating        *float64 `json:"rating"`
	Liked         bool     `json:"liked"`
	Review        string   `json:"review"`
	WatchedAt     string   `json:"watched_at"`
}

func (h *DiaryHandler) List(c *gin.Context) {
	entries := []models.DiaryEntry{}
	if err := h.db.Where("user_id = ?", currentUser(c).ID).Order("watched_at DESC, created_at DESC").Find(&entries).Error; err != nil {
		log.Printf("erro ao listar diário: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o diário.")
		return
	}
	c.JSON(http.StatusOK, entries)
}

func (h *DiaryHandler) Get(c *gin.Context) {
	tmdbID, ok := parsePositiveID(c, "tmdbId")
	if !ok {
		return
	}
	entry, found, err := h.findByTmdbID(currentUser(c).ID, tmdbID)
	if err != nil {
		log.Printf("erro ao buscar registro %d: %v", tmdbID, err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o registro.")
		return
	}
	if !found {
		respondError(c, http.StatusNotFound, "entry_not_found", "Este filme ainda não está no seu diário.")
		return
	}
	c.JSON(http.StatusOK, entry)
}

func (h *DiaryHandler) Upsert(c *gin.Context) {
	var req diaryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	if message := normalizeAndValidate(&req); message != "" {
		respondError(c, http.StatusBadRequest, "validation_error", message)
		return
	}

	entry, found, err := h.findByTmdbID(currentUser(c).ID, req.TmdbID)
	if err != nil {
		log.Printf("erro ao buscar registro %d: %v", req.TmdbID, err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar o registro.")
		return
	}

	applyRequest(&entry, req)
	entry.UserID = currentUser(c).ID

	if found {
		err = h.db.Save(&entry).Error
	} else {
		err = h.db.Create(&entry).Error
	}
	if err != nil {
		log.Printf("erro ao salvar registro %d: %v", req.TmdbID, err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar o registro.")
		return
	}

	status := http.StatusCreated
	if found {
		status = http.StatusOK
	} else {
		removeFromWatchlist(h.db, entry.UserID, entry.TmdbID)
	}
	c.JSON(status, entry)
}

func (h *DiaryHandler) Delete(c *gin.Context) {
	tmdbID, ok := parsePositiveID(c, "tmdbId")
	if !ok {
		return
	}
	result := h.db.Where("user_id = ? AND tmdb_id = ?", currentUser(c).ID, tmdbID).Delete(&models.DiaryEntry{})
	if result.Error != nil {
		log.Printf("erro ao remover registro %d: %v", tmdbID, result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível remover o registro.")
		return
	}
	if result.RowsAffected == 0 {
		respondError(c, http.StatusNotFound, "entry_not_found", "Este filme não está no seu diário.")
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *DiaryHandler) findByTmdbID(userID uint, tmdbID int) (models.DiaryEntry, bool, error) {
	var entry models.DiaryEntry
	result := h.db.Where("user_id = ? AND tmdb_id = ?", userID, tmdbID).Limit(1).Find(&entry)
	return entry, result.RowsAffected > 0, result.Error
}

func normalizeAndValidate(req *diaryRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.OriginalTitle = strings.TrimSpace(req.OriginalTitle)
	req.ReleaseDate = strings.TrimSpace(req.ReleaseDate)
	req.PosterPath = strings.TrimSpace(req.PosterPath)
	req.BackdropPath = strings.TrimSpace(req.BackdropPath)
	req.Overview = strings.TrimSpace(req.Overview)
	req.Director = strings.TrimSpace(req.Director)
	req.Review = strings.TrimSpace(req.Review)
	req.WatchedAt = strings.TrimSpace(req.WatchedAt)

	if req.TmdbID <= 0 {
		return "O ID do filme no TMDB é obrigatório."
	}
	if req.Title == "" {
		return "O título do filme é obrigatório."
	}
	if tooLong(req.Title, maxTitleLength) || tooLong(req.OriginalTitle, maxTitleLength) {
		return "O título é longo demais."
	}
	if req.ReleaseDate != "" {
		if _, err := time.Parse(dateLayout, req.ReleaseDate); err != nil {
			return "A data de lançamento deve estar no formato AAAA-MM-DD."
		}
	}
	if tooLong(req.PosterPath, maxPathLength) || tooLong(req.BackdropPath, maxPathLength) {
		return "Caminho de imagem inválido."
	}
	if tooLong(req.Overview, maxTextLength) {
		return "A sinopse é longa demais."
	}
	if tooLong(req.Director, maxDirectorLength) {
		return "O nome do diretor é longo demais."
	}

	genres := make([]string, 0, len(req.Genres))
	for _, genre := range req.Genres {
		genre = strings.TrimSpace(genre)
		if genre == "" {
			continue
		}
		if tooLong(genre, maxGenreLength) {
			return "Nome de gênero longo demais."
		}
		genres = append(genres, genre)
	}
	if len(genres) > maxGenres {
		return "Gêneros demais para um único filme."
	}
	req.Genres = genres

	if req.Runtime != nil {
		if *req.Runtime < 0 || *req.Runtime > 2000 {
			return "Duração inválida."
		}
		if *req.Runtime == 0 {
			req.Runtime = nil
		}
	}

	if req.Rating != nil {
		rating := *req.Rating
		switch {
		case rating == 0:
			req.Rating = nil
		case rating < 0.5 || rating > 5 || rating*2 != math.Trunc(rating*2):
			return "A nota deve ir de 0,5 a 5 estrelas, em incrementos de 0,5."
		}
	}

	if tooLong(req.Review, maxReviewLength) {
		return "A resenha é longa demais."
	}

	// Data vazia significa "assistido, sem data": não inventamos uma data.
	if req.WatchedAt != "" {
		if _, err := time.Parse(dateLayout, req.WatchedAt); err != nil {
			return "A data em que assistiu deve estar no formato AAAA-MM-DD."
		}
		if req.WatchedAt > time.Now().Format(dateLayout) {
			return "A data em que assistiu não pode estar no futuro."
		}
	}

	return ""
}

func applyRequest(entry *models.DiaryEntry, req diaryRequest) {
	entry.TmdbID = req.TmdbID
	entry.Title = req.Title
	entry.OriginalTitle = req.OriginalTitle
	entry.ReleaseDate = req.ReleaseDate
	entry.Year = models.YearFromDate(req.ReleaseDate)
	entry.PosterPath = req.PosterPath
	entry.BackdropPath = req.BackdropPath
	entry.Overview = req.Overview
	entry.Director = req.Director
	entry.Genres = req.Genres
	entry.Runtime = req.Runtime
	entry.Rating = req.Rating
	entry.Liked = req.Liked
	entry.Review = req.Review
	entry.WatchedAt = req.WatchedAt
}

func tooLong(value string, limit int) bool {
	return utf8.RuneCountInString(value) > limit
}
