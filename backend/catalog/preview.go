package catalog

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"hadezbox/services"
)

const (
	MaxRows       = 500
	maxCandidates = 5
	maxTitleRunes = 300
	minYear       = 1874
	concurrency   = 4
)

type Status string

const (
	StatusFound      Status = "found"       // um único filme do TMDB com o mesmo título e ano
	StatusAmbiguous  Status = "ambiguous"   // precisa de escolha: vários candidatos ou título diferente
	StatusNotFound   Status = "not_found"   // nada no TMDB com esse título perto desse ano
	StatusInDiary    Status = "in_diary"    // já está no diário (não será alterado)
	StatusDuplicate  Status = "duplicate"   // repete outra linha da própria lista
	StatusInvalid    Status = "invalid"     // dados inválidos (título vazio, ano impossível…)
	StatusNotWatched Status = "not_watched" // marcado como não assistido: não entra no diário
	StatusError      Status = "error"       // o TMDB falhou para esta linha
)

// Row é uma linha da lista a importar.
type Row struct {
	Title   string   `json:"title"`
	Year    int      `json:"year"`
	Watched *bool    `json:"watched"`
	Rating  *float64 `json:"rating"`
	Liked   bool     `json:"liked"`
}

// Existing é um filme que já está no diário.
type Existing struct {
	TmdbID        int
	Title         string
	OriginalTitle string
	Year          int
}

type Candidate struct {
	TmdbID        int    `json:"tmdb_id"`
	Title         string `json:"title"`
	OriginalTitle string `json:"original_title"`
	Year          int    `json:"year"`
	PosterPath    string `json:"poster_path"`
	Overview      string `json:"overview"`
	ExactTitle    bool   `json:"exact_title"`
	InDiary       bool   `json:"in_diary"`
}

type Item struct {
	Line       int         `json:"line"` // posição na lista, a partir de 1
	Title      string      `json:"title"`
	Year       int         `json:"year"`
	Rating     *float64    `json:"rating"`
	Liked      bool        `json:"liked"`
	Status     Status      `json:"status"`
	Message    string      `json:"message"`
	Match      *Candidate  `json:"match,omitempty"`
	Candidates []Candidate `json:"candidates,omitempty"`
	SameAsLine int         `json:"same_as_line,omitempty"`
}

type Summary struct {
	Total  int            `json:"total"`
	Counts map[Status]int `json:"counts"`
}

// Searcher é a busca do TMDB (o serviço real ou um falso nos testes).
type Searcher interface {
	SearchMovie(ctx context.Context, query string, year int) (*services.MoviePage, error)
}

// Preview confere cada linha sem gravar nada: valida, procura repetições na lista e no diário
// e busca o filme no TMDB. O resultado diz o que aconteceria em cada linha.
func Preview(ctx context.Context, s Searcher, rows []Row, diary []Existing, now time.Time) ([]Item, Summary) {
	items := make([]Item, len(rows))
	byKey := map[string]int{}
	diaryByKey := map[string]Existing{}
	diaryByID := map[int]Existing{}
	for _, e := range diary {
		diaryByID[e.TmdbID] = e
		for _, t := range []string{e.Title, e.OriginalTitle} {
			if strings.TrimSpace(t) != "" {
				diaryByKey[Key(t, e.Year)] = e
			}
		}
	}

	var toSearch []int
	for i, r := range rows {
		it := &items[i]
		it.Line = i + 1
		it.Title = strings.TrimSpace(r.Title)
		it.Year = r.Year
		it.Rating = r.Rating
		it.Liked = r.Liked
		if msg := validate(it.Title, r, now); msg != "" {
			it.Status, it.Message = StatusInvalid, msg
			continue
		}
		if r.Watched != nil && !*r.Watched {
			it.Status, it.Message = StatusNotWatched, "Marcado como não assistido: não entra no diário."
			continue
		}
		key := Key(it.Title, it.Year)
		if first, ok := byKey[key]; ok {
			it.Status, it.SameAsLine = StatusDuplicate, first
			it.Message = fmt.Sprintf("Repete a linha %d (mesmo título e ano).", first)
			continue
		}
		byKey[key] = it.Line
		if e, ok := diaryByKey[key]; ok {
			it.Status = StatusInDiary
			it.Match = &Candidate{TmdbID: e.TmdbID, Title: e.Title, OriginalTitle: e.OriginalTitle, Year: e.Year, InDiary: true}
			it.Message = "Já está no seu diário; nada será alterado."
			continue
		}
		toSearch = append(toSearch, i)
	}

	var wg sync.WaitGroup
	sem := make(chan struct{}, concurrency)
	for _, i := range toSearch {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			resolve(ctx, s, &items[i], diaryByID)
		}()
	}
	wg.Wait()

	// Duas linhas diferentes que apontam para o mesmo filme do TMDB: a segunda é repetição.
	byMatch := map[int]int{}
	for i := range items {
		it := &items[i]
		if it.Status != StatusFound || it.Match == nil {
			continue
		}
		if first, ok := byMatch[it.Match.TmdbID]; ok {
			it.Status, it.SameAsLine = StatusDuplicate, first
			it.Message = fmt.Sprintf("É o mesmo filme da linha %d.", first)
			continue
		}
		byMatch[it.Match.TmdbID] = it.Line
	}

	sum := Summary{Total: len(items), Counts: map[Status]int{}}
	for _, it := range items {
		sum.Counts[it.Status]++
	}
	return items, sum
}

func validate(title string, r Row, now time.Time) string {
	switch {
	case title == "":
		return "Título vazio."
	case utf8.RuneCountInString(title) > maxTitleRunes:
		return "Título longo demais."
	case r.Year != 0 && (r.Year < minYear || r.Year > now.Year()+1):
		return fmt.Sprintf("Ano %d impossível.", r.Year)
	}
	if r.Rating != nil {
		v := *r.Rating
		if v != 0 && (v < 0.5 || v > 5 || v*2 != math.Trunc(v*2)) {
			return "Nota deve ir de 0,5 a 5, em incrementos de 0,5."
		}
	}
	return ""
}

// resolve busca a linha no TMDB e decide o status.
func resolve(ctx context.Context, s Searcher, it *Item, diaryByID map[int]Existing) {
	cands, err := search(ctx, s, it.Title, it.Year)
	if err != nil {
		it.Status = StatusError
		it.Message = "Não foi possível consultar o TMDB para esta linha. Tente analisar de novo."
		if errors.Is(err, services.ErrRateLimited) {
			it.Message = "O TMDB limitou as consultas. Tente analisar de novo em instantes."
		}
		return
	}
	for i := range cands {
		_, cands[i].InDiary = diaryByID[cands[i].TmdbID]
	}
	if len(cands) == 0 {
		it.Status, it.Message = StatusNotFound, "Nenhum filme com esse título perto desse ano no TMDB."
		return
	}

	var exact []Candidate
	for _, c := range cands {
		if c.ExactTitle && (it.Year == 0 || c.Year == it.Year) {
			exact = append(exact, c)
		}
	}
	if len(exact) == 1 {
		m := exact[0]
		it.Match = &m
		if m.InDiary {
			it.Status, it.Message = StatusInDiary, "Já está no seu diário; nada será alterado."
			return
		}
		it.Status, it.Message = StatusFound, "Encontrado no TMDB."
		return
	}
	it.Status, it.Candidates = StatusAmbiguous, cands
	if len(exact) > 1 {
		it.Message = "Há mais de um filme com esse título e ano. Escolha o certo."
	} else {
		it.Message = "O título no TMDB é diferente ou o ano não bate. Confira e escolha."
	}
}

// search procura com o ano exato; sem resultado, procura sem ano e aceita até 1 ano de
// diferença (estreias em anos diferentes por país). Se ainda assim nada aparecer, tenta as
// primeiras palavras do título: a busca do TMDB às vezes não acha títulos traduzidos longos
// (ex.: "Brilho Eterno de uma Mente sem Lembranças"). O que vem daí continua passando pela
// mesma regra: só é "encontrado" se o título inteiro e o ano baterem.
func search(ctx context.Context, s Searcher, title string, year int) ([]Candidate, error) {
	page, err := s.SearchMovie(ctx, title, year)
	if err != nil {
		return nil, err
	}
	results := page.Results
	if len(results) == 0 && year > 0 {
		if results, err = searchNear(ctx, s, title, year); err != nil {
			return nil, err
		}
	}
	if short := shortQuery(title); len(results) == 0 && short != "" {
		if year > 0 {
			results, err = searchNear(ctx, s, short, year)
		} else if page, err = s.SearchMovie(ctx, short, 0); err == nil {
			results = page.Results
		}
		if err != nil {
			return nil, err
		}
	}
	norm := NormalizeTitle(title)
	out := []Candidate{}
	for _, m := range results {
		if len(out) == maxCandidates {
			break
		}
		out = append(out, Candidate{
			TmdbID: m.ID, Title: m.Title, OriginalTitle: m.OriginalTitle, Year: yearOf(m),
			PosterPath: m.PosterPath, Overview: m.Overview,
			ExactTitle: NormalizeTitle(m.Title) == norm || NormalizeTitle(m.OriginalTitle) == norm,
		})
	}
	return out, nil
}

// searchNear busca sem ano e fica com o que estreou até 1 ano antes ou depois.
func searchNear(ctx context.Context, s Searcher, query string, year int) ([]services.MovieSummary, error) {
	page, err := s.SearchMovie(ctx, query, 0)
	if err != nil {
		return nil, err
	}
	var out []services.MovieSummary
	for _, m := range page.Results {
		if y := yearOf(m); y != 0 && abs(y-year) <= 1 {
			out = append(out, m)
		}
	}
	return out, nil
}

// shortQuery devolve as duas primeiras palavras de um título com 4 palavras ou mais
// ("" quando o título já é curto e não há o que encurtar).
func shortQuery(title string) string {
	words := strings.Fields(title)
	if len(words) < 4 {
		return ""
	}
	return words[0] + " " + words[1]
}

func yearOf(m services.MovieSummary) int {
	if m.Year != nil {
		return *m.Year
	}
	return 0
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
