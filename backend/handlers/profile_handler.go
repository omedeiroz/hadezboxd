package handlers

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hadezbox/models"
)

const (
	maxFavorites         = 5
	maxDisplayNameLength = 50
	maxBioLength         = 500
)

type ProfileHandler struct {
	db *gorm.DB
}

func NewProfileHandler(db *gorm.DB) *ProfileHandler {
	return &ProfileHandler{db: db}
}

type profileResponse struct {
	User      *models.User          `json:"user"`
	Favorites []models.FavoriteFilm `json:"favorites"`
}

type favoriteRequest struct {
	Position    int    `json:"position"`
	TmdbID      int    `json:"tmdb_id"`
	Title       string `json:"title"`
	ReleaseDate string `json:"release_date"`
	PosterPath  string `json:"poster_path"`
}

type updateProfileRequest struct {
	DisplayName string            `json:"display_name"`
	Bio         string            `json:"bio"`
	Favorites   []favoriteRequest `json:"favorites"`
}

func (h *ProfileHandler) Get(c *gin.Context) {
	user := currentUser(c)
	favorites, err := h.favorites(user.ID)
	if err != nil {
		log.Printf("erro ao carregar favoritos: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o perfil.")
		return
	}
	c.JSON(http.StatusOK, profileResponse{User: user, Favorites: favorites})
}

func (h *ProfileHandler) Update(c *gin.Context) {
	user := currentUser(c)

	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	if message := normalizeProfile(&req); message != "" {
		respondError(c, http.StatusBadRequest, "validation_error", message)
		return
	}

	err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]any{
			"display_name": req.DisplayName,
			"bio":          req.Bio,
		}).Error; err != nil {
			return err
		}
		if err := tx.Where("user_id = ?", user.ID).Delete(&models.FavoriteFilm{}).Error; err != nil {
			return err
		}
		for _, fav := range req.Favorites {
			favorite := models.FavoriteFilm{
				UserID:      user.ID,
				Position:    fav.Position,
				TmdbID:      fav.TmdbID,
				Title:       fav.Title,
				ReleaseDate: fav.ReleaseDate,
				Year:        models.YearFromDate(fav.ReleaseDate),
				PosterPath:  fav.PosterPath,
			}
			if err := tx.Create(&favorite).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		log.Printf("erro ao salvar perfil: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível salvar o perfil.")
		return
	}

	user.DisplayName = req.DisplayName
	user.Bio = req.Bio
	favorites, err := h.favorites(user.ID)
	if err != nil {
		log.Printf("erro ao carregar favoritos: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Perfil salvo, mas não foi possível recarregá-lo.")
		return
	}
	c.JSON(http.StatusOK, profileResponse{User: user, Favorites: favorites})
}

func (h *ProfileHandler) favorites(userID uint) ([]models.FavoriteFilm, error) {
	favorites := []models.FavoriteFilm{}
	err := h.db.Where("user_id = ?", userID).Order("position").Find(&favorites).Error
	return favorites, err
}

func normalizeProfile(req *updateProfileRequest) string {
	req.DisplayName = strings.TrimSpace(req.DisplayName)
	req.Bio = strings.TrimSpace(req.Bio)

	if tooLong(req.DisplayName, maxDisplayNameLength) {
		return "O nome de exibição pode ter no máximo 50 caracteres."
	}
	if tooLong(req.Bio, maxBioLength) {
		return "A bio pode ter no máximo 500 caracteres."
	}
	if len(req.Favorites) > maxFavorites {
		return fmt.Sprintf("Escolha no máximo %d filmes favoritos.", maxFavorites)
	}

	positions := make(map[int]bool, len(req.Favorites))
	films := make(map[int]bool, len(req.Favorites))
	for i := range req.Favorites {
		fav := &req.Favorites[i]
		fav.Title = strings.TrimSpace(fav.Title)
		fav.ReleaseDate = strings.TrimSpace(fav.ReleaseDate)
		fav.PosterPath = strings.TrimSpace(fav.PosterPath)

		if fav.Position < 1 || fav.Position > maxFavorites || positions[fav.Position] {
			return "Posição de favorito inválida."
		}
		if fav.TmdbID <= 0 || fav.Title == "" {
			return "Filme favorito inválido."
		}
		if films[fav.TmdbID] {
			return "O mesmo filme não pode aparecer duas vezes nos favoritos."
		}
		if tooLong(fav.Title, maxTitleLength) || tooLong(fav.PosterPath, maxPathLength) {
			return "Dados do filme favorito longos demais."
		}
		if fav.ReleaseDate != "" {
			if _, err := time.Parse(dateLayout, fav.ReleaseDate); err != nil {
				return "Data de lançamento do favorito inválida."
			}
		}
		positions[fav.Position] = true
		films[fav.TmdbID] = true
	}
	return ""
}
