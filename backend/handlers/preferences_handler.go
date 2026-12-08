package handlers

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hadezbox/models"
)

const firstFilmYear = 1874

var eraModes = map[string]bool{"modern": true, "modern_open": true, "all": true, "classics": true, "custom": true}

type PreferencesHandler struct {
	db *gorm.DB
}

func NewPreferencesHandler(db *gorm.DB) *PreferencesHandler {
	return &PreferencesHandler{db: db}
}

// loadPickPreferences devolve as preferências salvas ou o padrão ("todas as épocas").
func loadPickPreferences(db *gorm.DB, userID uint) (models.PickPreferences, error) {
	prefs := models.PickPreferences{UserID: userID, Era: "all"}
	result := db.Where("user_id = ?", userID).Limit(1).Find(&prefs)
	if result.Error != nil {
		return prefs, result.Error
	}
	if prefs.Era == "" {
		prefs.Era = "all"
	}
	return prefs, nil
}

func (h *PreferencesHandler) Get(c *gin.Context) {
	prefs, err := loadPickPreferences(h.db, currentUser(c).ID)
	if err != nil {
		log.Printf("erro ao carregar preferências: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar suas preferências.")
		return
	}
	c.JSON(http.StatusOK, prefs)
}

func (h *PreferencesHandler) Update(c *gin.Context) {
	var req models.PickPreferences
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	if message := normalizePreferences(&req, time.Now().Year()); message != "" {
		respondError(c, http.StatusBadRequest, "validation_error", message)
		return
	}
	req.UserID = currentUser(c).ID
	err := h.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"era", "year_from", "year_to", "year_strict", "updated_at"}),
	}).Create(&req).Error
	if err != nil {
		log.Printf("erro ao salvar preferências: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar suas preferências.")
		return
	}
	c.JSON(http.StatusOK, req)
}

func normalizePreferences(p *models.PickPreferences, currentYear int) string {
	if p.Era == "" {
		p.Era = "all"
	}
	if !eraModes[p.Era] {
		return "Preferência de época inválida."
	}
	if p.Era != "custom" {
		// Intervalo de anos só existe no modo personalizado.
		p.YearFrom, p.YearTo, p.YearStrict = nil, nil, false
		return ""
	}
	if p.YearFrom == nil && p.YearTo == nil {
		return "Informe ao menos um ano para o intervalo personalizado."
	}
	for _, y := range []*int{p.YearFrom, p.YearTo} {
		if y != nil && (*y < firstFilmYear || *y > currentYear+1) {
			return "Os anos do intervalo precisam estar entre 1874 e o ano que vem."
		}
	}
	if p.YearFrom != nil && p.YearTo != nil && *p.YearFrom > *p.YearTo {
		return "O ano inicial não pode ser depois do ano final."
	}
	return ""
}
