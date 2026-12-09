package handlers

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hadezbox/models"
)

// WatchlistHandler cuida da lista "Quero assistir". Um filme que já está no diário não entra
// na lista, e registrar um filme no diário o tira da lista (ver removeFromWatchlist).
type WatchlistHandler struct {
	db *gorm.DB
}

func NewWatchlistHandler(db *gorm.DB) *WatchlistHandler {
	return &WatchlistHandler{db: db}
}

type watchlistRequest struct {
	TmdbID        int    `json:"tmdb_id"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	ReleaseDate   string `json:"release_date"`
	PosterPath    string `json:"poster_path"`
}

func (h *WatchlistHandler) List(c *gin.Context) {
	items := []models.WatchlistItem{}
	if err := h.db.Where("user_id = ?", currentUser(c).ID).Order("created_at DESC, id DESC").Find(&items).Error; err != nil {
		log.Printf("erro ao listar quero assistir: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar sua lista.")
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *WatchlistHandler) Get(c *gin.Context) {
	tmdbID, ok := parsePositiveID(c, "tmdbId")
	if !ok {
		return
	}
	var item models.WatchlistItem
	result := h.db.Where("user_id = ? AND tmdb_id = ?", currentUser(c).ID, tmdbID).Limit(1).Find(&item)
	if result.Error != nil {
		log.Printf("erro ao buscar quero assistir %d: %v", tmdbID, result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar sua lista.")
		return
	}
	if result.RowsAffected == 0 {
		respondError(c, http.StatusNotFound, "not_in_watchlist", "Este filme não está na sua lista.")
		return
	}
	c.JSON(http.StatusOK, item)
}

// Add põe o filme na lista. Repetir o pedido não duplica: devolve o item que já existe.
func (h *WatchlistHandler) Add(c *gin.Context) {
	var req watchlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	if message := normalizeWatchlist(&req); message != "" {
		respondError(c, http.StatusBadRequest, "validation_error", message)
		return
	}
	userID := currentUser(c).ID

	var watched int64
	if err := h.db.Model(&models.DiaryEntry{}).Where("user_id = ? AND tmdb_id = ?", userID, req.TmdbID).Count(&watched).Error; err != nil {
		log.Printf("erro ao conferir diário %d: %v", req.TmdbID, err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar na sua lista.")
		return
	}
	if watched > 0 {
		respondError(c, http.StatusConflict, "already_watched", "Este filme já está no seu diário.")
		return
	}

	item := models.WatchlistItem{
		UserID:        userID,
		TmdbID:        req.TmdbID,
		Title:         req.Title,
		OriginalTitle: req.OriginalTitle,
		ReleaseDate:   req.ReleaseDate,
		Year:          models.YearFromDate(req.ReleaseDate),
		PosterPath:    req.PosterPath,
		// O Postgres guarda microssegundos: truncar antes faz a resposta bater com o que fica gravado.
		CreatedAt: time.Now().Truncate(time.Microsecond),
	}
	result := h.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&item)
	if result.Error != nil {
		log.Printf("erro ao salvar quero assistir %d: %v", req.TmdbID, result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar na sua lista.")
		return
	}
	if result.RowsAffected == 0 {
		// Já estava na lista: devolve o que existe, sem mexer na data em que entrou.
		var existing models.WatchlistItem
		if err := h.db.Where("user_id = ? AND tmdb_id = ?", userID, req.TmdbID).First(&existing).Error; err != nil {
			log.Printf("erro ao reler quero assistir %d: %v", req.TmdbID, err)
			respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar na sua lista.")
			return
		}
		c.JSON(http.StatusOK, existing)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *WatchlistHandler) Delete(c *gin.Context) {
	tmdbID, ok := parsePositiveID(c, "tmdbId")
	if !ok {
		return
	}
	result := h.db.Where("user_id = ? AND tmdb_id = ?", currentUser(c).ID, tmdbID).Delete(&models.WatchlistItem{})
	if result.Error != nil {
		log.Printf("erro ao remover quero assistir %d: %v", tmdbID, result.Error)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível remover da sua lista.")
		return
	}
	if result.RowsAffected == 0 {
		respondError(c, http.StatusNotFound, "not_in_watchlist", "Este filme não está na sua lista.")
		return
	}
	c.Status(http.StatusNoContent)
}

func normalizeWatchlist(req *watchlistRequest) string {
	req.Title = strings.TrimSpace(req.Title)
	req.OriginalTitle = strings.TrimSpace(req.OriginalTitle)
	req.ReleaseDate = strings.TrimSpace(req.ReleaseDate)
	req.PosterPath = strings.TrimSpace(req.PosterPath)
	switch {
	case req.TmdbID <= 0:
		return "O ID do filme no TMDB é obrigatório."
	case req.Title == "":
		return "O título do filme é obrigatório."
	case tooLong(req.Title, maxTitleLength) || tooLong(req.OriginalTitle, maxTitleLength):
		return "O título é longo demais."
	case tooLong(req.PosterPath, maxPathLength):
		return "Caminho de imagem inválido."
	}
	if req.ReleaseDate != "" {
		if _, err := time.Parse(dateLayout, req.ReleaseDate); err != nil {
			return "A data de lançamento deve estar no formato AAAA-MM-DD."
		}
	}
	return ""
}

// removeFromWatchlist tira da lista "Quero assistir" filmes que acabaram de entrar no diário.
// Uma falha aqui não desfaz o registro no diário: só fica no log.
func removeFromWatchlist(db *gorm.DB, userID uint, tmdbIDs ...int) {
	if len(tmdbIDs) == 0 {
		return
	}
	if err := db.Where("user_id = ? AND tmdb_id IN ?", userID, tmdbIDs).Delete(&models.WatchlistItem{}).Error; err != nil {
		log.Printf("erro ao tirar filmes assistidos da lista quero assistir: %v", err)
	}
}
