package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"hadezbox/catalog"
	"hadezbox/models"
	"hadezbox/services"
)

const (
	maxImportItems    = 300
	maxImportBody     = 1 << 20 // 1 MB: bem mais que 500 linhas de título e ano
	importConcurrency = 4
)

// ImportSource é o que a importação usa do TMDB.
type ImportSource interface {
	catalog.Searcher
	Details(ctx context.Context, id int) (*services.MovieDetails, error)
}

type ImportHandler struct {
	db  *gorm.DB
	src ImportSource
}

func NewImportHandler(db *gorm.DB, src ImportSource) *ImportHandler {
	return &ImportHandler{db: db, src: src}
}

type previewRequest struct {
	Movies []catalog.Row `json:"movies"`
}

// Preview confere a lista sem gravar nada.
func (h *ImportHandler) Preview(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBody)
	var req previewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "A lista enviada não é um JSON válido.")
		return
	}
	if len(req.Movies) == 0 {
		respondError(c, http.StatusBadRequest, "validation_error", "A lista está vazia.")
		return
	}
	if len(req.Movies) > catalog.MaxRows {
		respondError(c, http.StatusBadRequest, "validation_error", "Lista grande demais: envie até 500 filmes por vez.")
		return
	}
	var diary []models.DiaryEntry
	if err := h.db.Select("tmdb_id", "title", "original_title", "year").Where("user_id = ?", currentUser(c).ID).Find(&diary).Error; err != nil {
		log.Printf("erro ao ler o diário para a importação: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o seu diário.")
		return
	}
	existing := make([]catalog.Existing, 0, len(diary))
	for _, d := range diary {
		e := catalog.Existing{TmdbID: d.TmdbID, Title: d.Title, OriginalTitle: d.OriginalTitle}
		if d.Year != nil {
			e.Year = *d.Year
		}
		existing = append(existing, e)
	}
	items, summary := catalog.Preview(c.Request.Context(), h.src, req.Movies, existing, time.Now())
	c.JSON(http.StatusOK, gin.H{"items": items, "summary": summary})
}

type commitItem struct {
	TmdbID int      `json:"tmdb_id"`
	Rating *float64 `json:"rating"`
	Liked  bool     `json:"liked"`
}

type commitRequest struct {
	Items []commitItem `json:"items"`
}

type commitResult struct {
	TmdbID int    `json:"tmdb_id"`
	Title  string `json:"title,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// Commit grava no diário os filmes confirmados. Nunca altera um registro existente.
func (h *ImportHandler) Commit(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportBody)
	var req commitRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		respondError(c, http.StatusBadRequest, "invalid_payload", "Os dados enviados não são um JSON válido.")
		return
	}
	if len(req.Items) == 0 {
		respondError(c, http.StatusBadRequest, "validation_error", "Nenhum filme selecionado.")
		return
	}
	if len(req.Items) > maxImportItems {
		respondError(c, http.StatusBadRequest, "validation_error", "Importe até 300 filmes por vez.")
		return
	}
	seen := map[int]bool{}
	for _, it := range req.Items {
		if it.TmdbID <= 0 {
			respondError(c, http.StatusBadRequest, "validation_error", "Há um filme sem ID do TMDB.")
			return
		}
		if seen[it.TmdbID] {
			respondError(c, http.StatusBadRequest, "validation_error", "O mesmo filme foi enviado duas vezes.")
			return
		}
		seen[it.TmdbID] = true
	}

	userID := currentUser(c).ID
	var (
		mu      sync.Mutex
		created = []commitResult{}
		skipped = []commitResult{}
		failed  = []commitResult{}
	)
	record := func(list *[]commitResult, r commitResult) {
		mu.Lock()
		defer mu.Unlock()
		*list = append(*list, r)
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, importConcurrency)
	for _, it := range req.Items {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			var count int64
			if err := h.db.Model(&models.DiaryEntry{}).Where("user_id = ? AND tmdb_id = ?", userID, it.TmdbID).Count(&count).Error; err != nil {
				record(&failed, commitResult{TmdbID: it.TmdbID, Reason: "Erro ao consultar o diário."})
				return
			}
			if count > 0 {
				record(&skipped, commitResult{TmdbID: it.TmdbID, Reason: "Já estava no diário; nada foi alterado."})
				return
			}
			details, err := h.src.Details(c.Request.Context(), it.TmdbID)
			if err != nil {
				reason := "Não foi possível buscar o filme no TMDB."
				if errors.Is(err, services.ErrNotFound) {
					reason = "Filme não encontrado no TMDB."
				}
				record(&failed, commitResult{TmdbID: it.TmdbID, Reason: reason})
				return
			}
			entry, msg := importEntry(details, it)
			if msg != "" {
				record(&failed, commitResult{TmdbID: it.TmdbID, Title: details.Title, Reason: msg})
				return
			}
			entry.UserID = userID
			// O índice único (usuário, filme) protege contra duas importações ao mesmo tempo.
			res := h.db.Clauses(clause.OnConflict{DoNothing: true}).Create(&entry)
			switch {
			case res.Error != nil:
				log.Printf("erro ao importar %d: %v", it.TmdbID, res.Error)
				record(&failed, commitResult{TmdbID: it.TmdbID, Title: details.Title, Reason: "Erro ao gravar no diário."})
			case res.RowsAffected == 0:
				record(&skipped, commitResult{TmdbID: it.TmdbID, Title: details.Title, Reason: "Já estava no diário; nada foi alterado."})
			default:
				record(&created, commitResult{TmdbID: it.TmdbID, Title: details.Title})
			}
		}()
	}
	wg.Wait()
	// O que entrou no diário sai do "Quero assistir".
	ids := make([]int, 0, len(created))
	for _, r := range created {
		ids = append(ids, r.TmdbID)
	}
	removeFromWatchlist(h.db, userID, ids...)
	c.JSON(http.StatusOK, gin.H{"created": created, "skipped": skipped, "failed": failed})
}

// importEntry monta o registro com os dados do TMDB e só o que veio da lista (nota, curtida).
// Sem data: a lista não informa quando o filme foi assistido, e nenhuma data é inventada.
func importEntry(d *services.MovieDetails, it commitItem) (models.DiaryEntry, string) {
	req := diaryRequest{
		TmdbID:        d.ID,
		Title:         d.Title,
		OriginalTitle: d.OriginalTitle,
		ReleaseDate:   d.ReleaseDate,
		PosterPath:    d.PosterPath,
		BackdropPath:  d.BackdropPath,
		Overview:      d.Overview,
		Director:      d.Director,
		Genres:        d.Genres,
		Runtime:       d.Runtime,
		Rating:        it.Rating,
		Liked:         it.Liked,
	}
	if req.Title == "" {
		req.Title = d.OriginalTitle
	}
	if msg := normalizeAndValidate(&req); msg != "" {
		return models.DiaryEntry{}, msg
	}
	var entry models.DiaryEntry
	applyRequest(&entry, req)
	return entry, ""
}
