package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"hadezbox/models"
)

const (
	tmdbBaseURL      = "https://api.themoviedb.org/3"
	ImageBaseURL     = "https://image.tmdb.org/t/p/"
	tmdbLanguage     = "pt-BR"
	placeholderToken = "COLE_AQUI_SEU_TOKEN_DE_LEITURA"
	requestTimeout   = 10 * time.Second
	cacheTTL         = 10 * time.Minute
	cacheMaxEntries  = 500
	maxResponseBytes = 5 << 20
	MaxPage          = 500
)

var (
	ErrNotConfigured = errors.New("tmdb não configurado")
	ErrUnauthorized  = errors.New("token do tmdb recusado")
	ErrNotFound      = errors.New("recurso não encontrado no tmdb")
	ErrRateLimited   = errors.New("limite de requisições do tmdb atingido")
	ErrUnavailable   = errors.New("tmdb indisponível")
)

type MovieSummary struct {
	ID               int    `json:"id"`
	Title            string `json:"title"`
	OriginalTitle    string `json:"original_title"`
	OriginalLanguage string `json:"original_language"`
	ReleaseDate      string `json:"release_date"`
	Year             *int   `json:"year"`
	PosterPath       string `json:"poster_path"`
	BackdropPath     string `json:"backdrop_path"`
	Overview         string `json:"overview"`
}

type MoviePage struct {
	Page         int            `json:"page"`
	TotalPages   int            `json:"total_pages"`
	TotalResults int            `json:"total_results"`
	Results      []MovieSummary `json:"results"`
}

type MovieDetails struct {
	MovieSummary
	Genres   []string `json:"genres"`
	Runtime  *int     `json:"runtime"`
	Director string   `json:"director"`
	Tagline  string   `json:"tagline"`
}

type CastMember struct {
	Name      string `json:"name"`
	Character string `json:"character"`
}

type Credits struct {
	Directors []string     `json:"directors"`
	Cast      []CastMember `json:"cast"`
}

type tmdbMovie struct {
	ID               int    `json:"id"`
	Title            string `json:"title"`
	OriginalTitle    string `json:"original_title"`
	OriginalLanguage string `json:"original_language"`
	ReleaseDate      string `json:"release_date"`
	PosterPath       string `json:"poster_path"`
	BackdropPath     string `json:"backdrop_path"`
	Overview         string `json:"overview"`
}

type tmdbPage struct {
	Page         int         `json:"page"`
	TotalPages   int         `json:"total_pages"`
	TotalResults int         `json:"total_results"`
	Results      []tmdbMovie `json:"results"`
}

type tmdbCredits struct {
	Cast []struct {
		Name      string `json:"name"`
		Character string `json:"character"`
	} `json:"cast"`
	Crew []struct {
		Name string `json:"name"`
		Job  string `json:"job"`
	} `json:"crew"`
}

type tmdbDetails struct {
	tmdbMovie
	Runtime int    `json:"runtime"`
	Tagline string `json:"tagline"`
	Genres  []struct {
		Name string `json:"name"`
	} `json:"genres"`
	Credits *tmdbCredits `json:"credits"`
}

type TMDBService struct {
	token  string
	client *http.Client
	cache  *responseCache
}

func NewTMDBService(token string) *TMDBService {
	token = strings.TrimSpace(token)
	if token == placeholderToken {
		token = ""
	}
	return &TMDBService{
		token:  token,
		client: &http.Client{Timeout: requestTimeout},
		cache:  newResponseCache(cacheTTL, cacheMaxEntries),
	}
}

func (s *TMDBService) Configured() bool {
	return s.token != ""
}

func (s *TMDBService) Popular(ctx context.Context, page int) (*MoviePage, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	var raw tmdbPage
	if err := s.get(ctx, "/movie/popular", params, &raw); err != nil {
		return nil, err
	}
	return toMoviePage(raw), nil
}

func (s *TMDBService) Search(ctx context.Context, query string, page int) (*MoviePage, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", strconv.Itoa(page))
	params.Set("include_adult", "false")
	var raw tmdbPage
	if err := s.get(ctx, "/search/movie", params, &raw); err != nil {
		return nil, err
	}
	return toMoviePage(raw), nil
}

func (s *TMDBService) Details(ctx context.Context, id int) (*MovieDetails, error) {
	params := url.Values{}
	params.Set("append_to_response", "credits")
	var raw tmdbDetails
	if err := s.get(ctx, "/movie/"+strconv.Itoa(id), params, &raw); err != nil {
		return nil, err
	}

	details := &MovieDetails{
		MovieSummary: toSummary(raw.tmdbMovie),
		Genres:       make([]string, 0, len(raw.Genres)),
		Tagline:      raw.Tagline,
	}
	for _, genre := range raw.Genres {
		details.Genres = append(details.Genres, genre.Name)
	}
	if raw.Runtime > 0 {
		runtime := raw.Runtime
		details.Runtime = &runtime
	}
	if raw.Credits != nil {
		details.Director = strings.Join(toCredits(*raw.Credits).Directors, ", ")
	}
	return details, nil
}

func (s *TMDBService) Credits(ctx context.Context, id int) (*Credits, error) {
	var raw tmdbCredits
	if err := s.get(ctx, "/movie/"+strconv.Itoa(id)+"/credits", url.Values{}, &raw); err != nil {
		return nil, err
	}
	credits := toCredits(raw)
	return &credits, nil
}

func (s *TMDBService) get(ctx context.Context, path string, params url.Values, out any) error {
	if !s.Configured() {
		return ErrNotConfigured
	}

	params.Set("language", tmdbLanguage)
	endpoint := tmdbBaseURL + path + "?" + params.Encode()

	if body, ok := s.cache.get(endpoint); ok {
		return json.Unmarshal(body, out)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		return ErrRateLimited
	default:
		return fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}

	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("%w: resposta inválida: %v", ErrUnavailable, err)
	}
	s.cache.set(endpoint, body)
	return nil
}

func toSummary(m tmdbMovie) MovieSummary {
	return MovieSummary{
		ID:               m.ID,
		Title:            m.Title,
		OriginalTitle:    m.OriginalTitle,
		OriginalLanguage: m.OriginalLanguage,
		ReleaseDate:      m.ReleaseDate,
		Year:             models.YearFromDate(m.ReleaseDate),
		PosterPath:       m.PosterPath,
		BackdropPath:     m.BackdropPath,
		Overview:         m.Overview,
	}
}

func toMoviePage(raw tmdbPage) *MoviePage {
	page := &MoviePage{
		Page:         raw.Page,
		TotalPages:   min(raw.TotalPages, MaxPage),
		TotalResults: raw.TotalResults,
		Results:      make([]MovieSummary, 0, len(raw.Results)),
	}
	seen := make(map[int]bool, len(raw.Results))
	for _, movie := range raw.Results {
		if movie.ID == 0 || seen[movie.ID] {
			continue
		}
		seen[movie.ID] = true
		page.Results = append(page.Results, toSummary(movie))
	}
	return page
}

func toCredits(raw tmdbCredits) Credits {
	credits := Credits{Directors: []string{}, Cast: []CastMember{}}
	for _, member := range raw.Crew {
		if member.Job == "Director" {
			credits.Directors = append(credits.Directors, member.Name)
		}
	}
	for i, member := range raw.Cast {
		if i >= 10 {
			break
		}
		credits.Cast = append(credits.Cast, CastMember{Name: member.Name, Character: member.Character})
	}
	return credits
}

type cacheEntry struct {
	body      []byte
	expiresAt time.Time
}

type responseCache struct {
	mu         sync.Mutex
	ttl        time.Duration
	maxEntries int
	entries    map[string]cacheEntry
}

func newResponseCache(ttl time.Duration, maxEntries int) *responseCache {
	return &responseCache{ttl: ttl, maxEntries: maxEntries, entries: make(map[string]cacheEntry)}
}

func (c *responseCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		delete(c.entries, key)
		return nil, false
	}
	return entry.body, true
}

func (c *responseCache) set(key string, body []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.entries) >= c.maxEntries {
		now := time.Now()
		for k, entry := range c.entries {
			if now.After(entry.expiresAt) {
				delete(c.entries, k)
			}
		}
		if len(c.entries) >= c.maxEntries {
			c.entries = make(map[string]cacheEntry)
		}
	}
	c.entries[key] = cacheEntry{body: body, expiresAt: time.Now().Add(c.ttl)}
}
