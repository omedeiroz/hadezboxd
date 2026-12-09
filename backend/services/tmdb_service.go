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
	maxAttempts      = 3               // 1 tentativa + 2 novas, em limite de requisições ou falha temporária
	maxRetryWait     = 5 * time.Second // nunca espera mais que isso entre tentativas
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
	ID               int     `json:"id"`
	Title            string  `json:"title"`
	OriginalTitle    string  `json:"original_title"`
	OriginalLanguage string  `json:"original_language"`
	ReleaseDate      string  `json:"release_date"`
	Year             *int    `json:"year"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	Overview         string  `json:"overview"`
	GenreIDs         []int   `json:"genre_ids,omitempty"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
	Popularity       float64 `json:"popularity"`
}

// Genre é um gênero do TMDB, com o nome em português.
type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// DiscoverParams são os filtros da rota /discover/movie do TMDB usados pelo sorteio.
// Campos zerados não são enviados.
type DiscoverParams struct {
	Page          int
	SortBy        string // ex.: "vote_average.desc", "popularity.desc"
	WithGenres    []int  // qualquer um destes (OU)
	WithoutGenres []int
	ReleasedFrom  string // AAAA-MM-DD
	ReleasedTo    string // AAAA-MM-DD
	RuntimeMin    int
	RuntimeMax    int
	VoteCountMin  int
	VoteCountMax  int
	VoteAvgMin    float64
	WithLanguage  string // idioma original (ISO 639-1)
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
	// Diretores um a um, primeiros nomes do elenco e países de produção (ISO 3166-1).
	Directors []string `json:"directors"`
	// Os mesmos diretores com o ID do TMDB, para o link da página de cada um.
	DirectorPeople []Person `json:"director_people"`
	Cast           []string `json:"cast"`
	Countries      []string `json:"countries"`
}

type CastMember struct {
	Name      string `json:"name"`
	Character string `json:"character"`
}

type Credits struct {
	Directors      []string     `json:"directors"`
	DirectorPeople []Person     `json:"director_people"`
	Cast           []CastMember `json:"cast"`
}

type tmdbMovie struct {
	ID               int     `json:"id"`
	Title            string  `json:"title"`
	OriginalTitle    string  `json:"original_title"`
	OriginalLanguage string  `json:"original_language"`
	ReleaseDate      string  `json:"release_date"`
	PosterPath       string  `json:"poster_path"`
	BackdropPath     string  `json:"backdrop_path"`
	Overview         string  `json:"overview"`
	GenreIDs         []int   `json:"genre_ids"`
	VoteAverage      float64 `json:"vote_average"`
	VoteCount        int     `json:"vote_count"`
	Popularity       float64 `json:"popularity"`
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
		ID   int    `json:"id"`
		Name string `json:"name"`
		Job  string `json:"job"`
	} `json:"crew"`
}

type tmdbDetails struct {
	tmdbMovie
	Runtime int    `json:"runtime"`
	Tagline string `json:"tagline"`
	Genres  []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"genres"`
	ProductionCountries []struct {
		ISO string `json:"iso_3166_1"`
	} `json:"production_countries"`
	Credits *tmdbCredits `json:"credits"`
}

type TMDBService struct {
	token   string
	client  *http.Client
	cache   *responseCache
	baseURL string
	// sleep espera entre tentativas; trocado nos testes para não atrasar.
	sleep func(ctx context.Context, d time.Duration) error
}

func NewTMDBService(token string) *TMDBService {
	token = strings.TrimSpace(token)
	if token == placeholderToken {
		token = ""
	}
	return &TMDBService{
		token:   token,
		client:  &http.Client{Timeout: requestTimeout},
		cache:   newResponseCache(cacheTTL, cacheMaxEntries),
		baseURL: tmdbBaseURL,
		sleep:   sleepContext,
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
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

// TopRated lista os filmes mais bem avaliados no TMDB; é a base de candidatos do sorteio.
func (s *TMDBService) TopRated(ctx context.Context, page int) (*MoviePage, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	var raw tmdbPage
	if err := s.get(ctx, "/movie/top_rated", params, &raw); err != nil {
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

// SearchMovie busca um filme pelo título, restringindo ao ano de lançamento quando year > 0.
func (s *TMDBService) SearchMovie(ctx context.Context, query string, year int) (*MoviePage, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", "1")
	params.Set("include_adult", "false")
	if year > 0 {
		params.Set("primary_release_year", strconv.Itoa(year))
	}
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
		MovieSummary:   toSummary(raw.tmdbMovie),
		Genres:         make([]string, 0, len(raw.Genres)),
		Tagline:        raw.Tagline,
		Directors:      []string{},
		DirectorPeople: []Person{},
		Cast:           []string{},
		Countries:      make([]string, 0, len(raw.ProductionCountries)),
	}
	details.GenreIDs = make([]int, 0, len(raw.Genres))
	for _, genre := range raw.Genres {
		details.Genres = append(details.Genres, genre.Name)
		details.GenreIDs = append(details.GenreIDs, genre.ID)
	}
	for _, country := range raw.ProductionCountries {
		details.Countries = append(details.Countries, country.ISO)
	}
	if raw.Runtime > 0 {
		runtime := raw.Runtime
		details.Runtime = &runtime
	}
	if raw.Credits != nil {
		credits := toCredits(*raw.Credits)
		details.Directors = credits.Directors
		details.DirectorPeople = credits.DirectorPeople
		details.Director = strings.Join(credits.Directors, ", ")
		for _, member := range credits.Cast {
			details.Cast = append(details.Cast, member.Name)
		}
	}
	return details, nil
}

// Discover lista filmes do TMDB com filtros (gêneros, datas, duração, votos).
func (s *TMDBService) Discover(ctx context.Context, p DiscoverParams) (*MoviePage, error) {
	params := url.Values{}
	params.Set("page", strconv.Itoa(max(1, min(p.Page, MaxPage))))
	params.Set("include_adult", "false")
	params.Set("include_video", "false")
	if p.SortBy != "" {
		params.Set("sort_by", p.SortBy)
	}
	if len(p.WithGenres) > 0 {
		params.Set("with_genres", joinInts(p.WithGenres, "|"))
	}
	if len(p.WithoutGenres) > 0 {
		params.Set("without_genres", joinInts(p.WithoutGenres, ","))
	}
	if p.ReleasedFrom != "" {
		params.Set("primary_release_date.gte", p.ReleasedFrom)
	}
	if p.ReleasedTo != "" {
		params.Set("primary_release_date.lte", p.ReleasedTo)
	}
	if p.RuntimeMin > 0 {
		params.Set("with_runtime.gte", strconv.Itoa(p.RuntimeMin))
	}
	if p.RuntimeMax > 0 {
		params.Set("with_runtime.lte", strconv.Itoa(p.RuntimeMax))
	}
	if p.VoteCountMin > 0 {
		params.Set("vote_count.gte", strconv.Itoa(p.VoteCountMin))
	}
	if p.VoteCountMax > 0 {
		params.Set("vote_count.lte", strconv.Itoa(p.VoteCountMax))
	}
	if p.VoteAvgMin > 0 {
		params.Set("vote_average.gte", strconv.FormatFloat(p.VoteAvgMin, 'f', 1, 64))
	}
	if p.WithLanguage != "" {
		params.Set("with_original_language", p.WithLanguage)
	}
	var raw tmdbPage
	if err := s.get(ctx, "/discover/movie", params, &raw); err != nil {
		return nil, err
	}
	return toMoviePage(raw), nil
}

// Genres lista os gêneros de filmes do TMDB, com nomes em português.
func (s *TMDBService) Genres(ctx context.Context) ([]Genre, error) {
	var raw struct {
		Genres []Genre `json:"genres"`
	}
	if err := s.get(ctx, "/genre/movie/list", url.Values{}, &raw); err != nil {
		return nil, err
	}
	if raw.Genres == nil {
		raw.Genres = []Genre{}
	}
	return raw.Genres, nil
}

func joinInts(values []int, sep string) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		parts = append(parts, strconv.Itoa(v))
	}
	return strings.Join(parts, sep)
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
	endpoint := s.baseURL + path + "?" + params.Encode()

	if body, ok := s.cache.get(endpoint); ok {
		return json.Unmarshal(body, out)
	}

	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		body, wait, err := s.fetch(ctx, endpoint)
		if err == nil {
			if err := json.Unmarshal(body, out); err != nil {
				return fmt.Errorf("%w: resposta inválida: %v", ErrUnavailable, err)
			}
			s.cache.set(endpoint, body)
			return nil
		}
		lastErr = err
		// Só vale tentar de novo em limite de requisições ou falha temporária.
		retryable := errors.Is(err, ErrRateLimited) || errors.Is(err, ErrUnavailable)
		if !retryable || attempt == maxAttempts || ctx.Err() != nil {
			break
		}
		if wait <= 0 {
			wait = time.Duration(attempt) * 500 * time.Millisecond
		}
		if err := s.sleep(ctx, min(wait, maxRetryWait)); err != nil {
			break
		}
	}
	return lastErr
}

// fetch faz uma requisição. Em 429, devolve quanto o TMDB pediu para esperar (Retry-After).
func (s *TMDBService) fetch(ctx context.Context, endpoint string) ([]byte, time.Duration, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("Accept", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	switch {
	case resp.StatusCode == http.StatusOK:
		return body, 0, nil
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, 0, ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return nil, 0, ErrNotFound
	case resp.StatusCode == http.StatusTooManyRequests:
		var wait time.Duration
		if secs, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && secs > 0 {
			wait = time.Duration(secs) * time.Second
		}
		return nil, wait, ErrRateLimited
	default:
		return nil, 0, fmt.Errorf("%w: status %d", ErrUnavailable, resp.StatusCode)
	}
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
		GenreIDs:         m.GenreIDs,
		VoteAverage:      m.VoteAverage,
		VoteCount:        m.VoteCount,
		Popularity:       m.Popularity,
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
	credits := Credits{Directors: []string{}, DirectorPeople: []Person{}, Cast: []CastMember{}}
	for _, member := range raw.Crew {
		if member.Job == "Director" {
			credits.Directors = append(credits.Directors, member.Name)
			credits.DirectorPeople = append(credits.DirectorPeople, Person{ID: member.ID, Name: member.Name})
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
