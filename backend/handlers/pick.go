package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"hadezbox/models"
	"hadezbox/recommend"
)

// maxRecentPicks limita quantos sorteios recentes o cliente pode pedir para evitar.
const maxRecentPicks = 50

type PickHandler struct {
	db  *gorm.DB
	rec *recommend.Recommender
}

func NewPickHandler(db *gorm.DB, source recommend.Source) *PickHandler {
	return &PickHandler{db: db, rec: recommend.New(source)}
}

// Random sorteia um filme personalizado que a pessoa ainda não registrou.
// Só lê: não grava diário, curtidas, notas nem preferências. As respostas do questionário
// chegam pela query string e valem só para este sorteio:
//
//	recent=1,2,3   últimos sorteios (o mais novo primeiro)
//	mood, time, discover, intensity, era   respostas do questionário
//	avoid=27,53    IDs de gêneros a evitar hoje
//	surprise=1     "Surpreenda-me": ignora o questionário
func (h *PickHandler) Random(c *gin.Context) {
	user := currentUser(c)

	var diary []models.DiaryEntry
	if err := h.db.Where("user_id = ?", user.ID).Find(&diary).Error; err != nil {
		log.Printf("erro ao ler o diário para o sorteio: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o seu diário.")
		return
	}
	var favorites []models.FavoriteFilm
	if err := h.db.Where("user_id = ?", user.ID).Find(&favorites).Error; err != nil {
		log.Printf("erro ao ler favoritos para o sorteio: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar o seu perfil.")
		return
	}
	prefs, err := loadPickPreferences(h.db, user.ID)
	if err != nil {
		log.Printf("erro ao ler preferências para o sorteio: %v", err)
		respondError(c, http.StatusInternalServerError, "database_error", "Não foi possível carregar suas preferências.")
		return
	}

	favoriteIDs := make([]int, 0, len(favorites))
	isFavorite := map[int]bool{}
	for _, f := range favorites {
		favoriteIDs = append(favoriteIDs, f.TmdbID)
		isFavorite[f.TmdbID] = true
	}
	entries := make([]recommend.Entry, 0, len(diary))
	for _, d := range diary {
		e := recommend.Entry{
			TmdbID:    d.TmdbID,
			Title:     d.Title,
			Genres:    d.Genres,
			Director:  d.Director,
			Liked:     d.Liked,
			Favorite:  isFavorite[d.TmdbID],
			HasReview: strings.TrimSpace(d.Review) != "",
		}
		if d.Year != nil {
			e.Year = *d.Year
		}
		if d.Rating != nil {
			e.Rating = *d.Rating
		}
		entries = append(entries, e)
	}

	result, err := h.rec.Pick(c.Request.Context(), recommend.Input{
		Entries:   entries,
		Favorites: favoriteIDs,
		Prefs:     toEraPrefs(prefs),
		Answers:   parseAnswers(c),
		Recent:    parseRecent(c.Query("recent")),
	})
	var none *recommend.NoCandidatesError
	switch {
	case errors.As(err, &none):
		c.AbortWithStatusJSON(http.StatusNotFound, gin.H{
			"error":       none.Error(),
			"code":        "no_candidates",
			"constraints": none.Constraints,
			"suggestions": none.Suggestions,
		})
	case err != nil:
		respondTMDBError(c, err)
	default:
		c.JSON(http.StatusOK, result)
	}
}

func toEraPrefs(p models.PickPreferences) recommend.EraPrefs {
	out := recommend.EraPrefs{Mode: p.Era, YearStrict: p.YearStrict}
	if p.YearFrom != nil {
		out.YearFrom = *p.YearFrom
	}
	if p.YearTo != nil {
		out.YearTo = *p.YearTo
	}
	return out
}

var (
	validDiscover  = map[string]bool{"similar": true, "acclaimed": true, "obscure": true, "foreign": true, "outside": true}
	validIntensity = map[string]bool{"light": true, "moderate": true, "heavy": true}
	validEra       = map[string]bool{"modern": true, "any": true, "classic": true, "surprise": true}
)

// parseAnswers lê o questionário. Valores desconhecidos contam como "sem resposta".
func parseAnswers(c *gin.Context) recommend.Answers {
	pick := func(key string, valid func(string) bool) string {
		v := strings.TrimSpace(c.Query(key))
		if valid(v) {
			return v
		}
		return ""
	}
	_, moodOK := recommend.Moods[c.Query("mood")]
	_, timeOK := recommend.Durations[c.Query("time")]
	a := recommend.Answers{
		Discover:  pick("discover", func(v string) bool { return validDiscover[v] }),
		Intensity: pick("intensity", func(v string) bool { return validIntensity[v] }),
		Era:       pick("era", func(v string) bool { return validEra[v] }),
		Avoid:     parseRecent(c.Query("avoid")),
		Surprise:  c.Query("surprise") == "1",
	}
	if moodOK {
		a.Mood = c.Query("mood")
	}
	if timeOK {
		a.Time = c.Query("time")
	}
	return a
}

// parseRecent lê uma lista "1,2,3": IDs positivos, sem repetição, no máximo maxRecentPicks.
// Valores inválidos são ignorados: é só uma preferência, não um dado do usuário.
func parseRecent(raw string) []int {
	ids := []int{}
	seen := map[int]bool{}
	for _, part := range strings.Split(raw, ",") {
		id, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil || id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
		if len(ids) == maxRecentPicks {
			break
		}
	}
	return ids
}
