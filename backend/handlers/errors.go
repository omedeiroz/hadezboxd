package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"hadezbox/services"
)

type errorResponse struct {
	Error string `json:"error"`
	Code  string `json:"code"`
}

func respondError(c *gin.Context, status int, code, message string) {
	c.AbortWithStatusJSON(status, errorResponse{Error: message, Code: code})
}

func respondTMDBError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, services.ErrNotConfigured):
		respondError(c, http.StatusServiceUnavailable, "tmdb_not_configured",
			"A chave do TMDB não está configurada. Defina TMDB_READ_ACCESS_TOKEN no arquivo backend/.env e reinicie o backend.")
	case errors.Is(err, services.ErrUnauthorized):
		respondError(c, http.StatusBadGateway, "tmdb_unauthorized",
			"O TMDB recusou o token configurado. Confira o token de leitura em backend/.env.")
	case errors.Is(err, services.ErrNotFound):
		respondError(c, http.StatusNotFound, "movie_not_found", "Filme não encontrado no TMDB.")
	case errors.Is(err, services.ErrRateLimited):
		respondError(c, http.StatusTooManyRequests, "tmdb_rate_limited",
			"Muitas consultas ao TMDB em pouco tempo. Aguarde alguns segundos e tente novamente.")
	default:
		log.Printf("erro ao consultar o TMDB: %v", err)
		respondError(c, http.StatusBadGateway, "tmdb_unavailable",
			"Não foi possível falar com o TMDB agora. Verifique sua conexão e tente novamente.")
	}
}

func parsePositiveID(c *gin.Context, param string) (int, bool) {
	id, err := strconv.Atoi(c.Param(param))
	if err != nil || id <= 0 {
		respondError(c, http.StatusBadRequest, "invalid_id", "ID de filme inválido.")
		return 0, false
	}
	return id, true
}

func parsePage(c *gin.Context) (int, bool) {
	raw := c.DefaultQuery("page", "1")
	page, err := strconv.Atoi(raw)
	if err != nil || page < 1 || page > services.MaxPage {
		respondError(c, http.StatusBadRequest, "invalid_page", "Página inválida. Use um número entre 1 e 500.")
		return 0, false
	}
	return page, true
}
