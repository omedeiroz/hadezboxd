package services

import (
	"context"
	"net/url"
	"sort"
	"strconv"
)

// Person é um diretor (ou outra pessoa do TMDB) com o ID para abrir a página dele.
type Person struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// PersonSummary é um resultado da busca de diretores.
type PersonSummary struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	ProfilePath string   `json:"profile_path"`
	KnownFor    []string `json:"known_for"` // títulos mais conhecidos, para distinguir homônimos
}

// DirectedFilm é um filme da filmografia de um diretor.
type DirectedFilm struct {
	MovieSummary
	Short bool `json:"short"` // curta-metragem (até maxShortRuntime minutos)
}

// PersonDetails é a página de um diretor: dados básicos e os filmes que dirigiu.
type PersonDetails struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	ProfilePath  string         `json:"profile_path"`
	Biography    string         `json:"biography"`
	Birthday     string         `json:"birthday"`
	Deathday     string         `json:"deathday"`
	PlaceOfBirth string         `json:"place_of_birth"`
	Department   string         `json:"known_for_department"`
	Films        []DirectedFilm `json:"films"`
}

const (
	maxShortRuntime = 40 // a Academia considera curta até 40 minutos
	maxShortPages   = 5
	directingDept   = "Directing"
)

type tmdbPerson struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	ProfilePath        string `json:"profile_path"`
	KnownForDepartment string `json:"known_for_department"`
	KnownFor           []struct {
		Title     string `json:"title"`
		MediaType string `json:"media_type"`
	} `json:"known_for"`
}

type tmdbPersonDetails struct {
	ID                 int    `json:"id"`
	Name               string `json:"name"`
	ProfilePath        string `json:"profile_path"`
	Biography          string `json:"biography"`
	Birthday           string `json:"birthday"`
	Deathday           string `json:"deathday"`
	PlaceOfBirth       string `json:"place_of_birth"`
	KnownForDepartment string `json:"known_for_department"`
	MovieCredits       *struct {
		Crew []struct {
			tmdbMovie
			Job string `json:"job"`
		} `json:"crew"`
	} `json:"movie_credits"`
}

// SearchDirectors busca pessoas pelo nome e fica só com quem trabalha principalmente com direção.
func (s *TMDBService) SearchDirectors(ctx context.Context, query string) ([]PersonSummary, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", "1")
	params.Set("include_adult", "false")
	var raw struct {
		Results []tmdbPerson `json:"results"`
	}
	if err := s.get(ctx, "/search/person", params, &raw); err != nil {
		return nil, err
	}
	return directorsOnly(raw.Results), nil
}

func directorsOnly(results []tmdbPerson) []PersonSummary {
	out := []PersonSummary{}
	seen := map[int]bool{}
	for _, p := range results {
		if p.ID == 0 || seen[p.ID] || p.KnownForDepartment != directingDept {
			continue
		}
		seen[p.ID] = true
		known := []string{}
		for _, k := range p.KnownFor {
			if k.MediaType == "movie" && k.Title != "" && len(known) < 3 {
				known = append(known, k.Title)
			}
		}
		out = append(out, PersonSummary{ID: p.ID, Name: p.Name, ProfilePath: p.ProfilePath, KnownFor: known})
	}
	return out
}

// Director traz a página de um diretor com os filmes que ele dirigiu, do mais novo ao mais
// antigo (os ainda sem data, que costumam ser anúncios, vêm primeiro). Os curtas são marcados
// com uma consulta ao /discover filtrando pela equipe e pela duração.
func (s *TMDBService) Director(ctx context.Context, id int) (*PersonDetails, error) {
	params := url.Values{}
	params.Set("append_to_response", "movie_credits")
	var raw tmdbPersonDetails
	if err := s.get(ctx, "/person/"+strconv.Itoa(id), params, &raw); err != nil {
		return nil, err
	}
	details := &PersonDetails{
		ID: raw.ID, Name: raw.Name, ProfilePath: raw.ProfilePath, Biography: raw.Biography,
		Birthday: raw.Birthday, Deathday: raw.Deathday, PlaceOfBirth: raw.PlaceOfBirth,
		Department: raw.KnownForDepartment, Films: []DirectedFilm{},
	}
	if raw.MovieCredits == nil {
		return details, nil
	}
	seen := map[int]bool{}
	for _, c := range raw.MovieCredits.Crew {
		if c.Job != "Director" || c.ID == 0 || seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		details.Films = append(details.Films, DirectedFilm{MovieSummary: toSummary(c.tmdbMovie)})
	}
	sortFilmography(details.Films)

	if len(details.Films) > 0 {
		shorts, err := s.shortsWithCrew(ctx, id)
		if err != nil {
			// Sem a marcação de curtas a página ainda serve: mostra tudo.
			return details, nil
		}
		for i := range details.Films {
			details.Films[i].Short = shorts[details.Films[i].ID]
		}
	}
	return details, nil
}

// shortsWithCrew lista os filmes de até maxShortRuntime minutos em que a pessoa está na equipe.
func (s *TMDBService) shortsWithCrew(ctx context.Context, personID int) (map[int]bool, error) {
	shorts := map[int]bool{}
	for page := 1; page <= maxShortPages; page++ {
		params := url.Values{}
		params.Set("with_crew", strconv.Itoa(personID))
		params.Set("with_runtime.gte", "1") // duração desconhecida (0) não conta como curta
		params.Set("with_runtime.lte", strconv.Itoa(maxShortRuntime))
		params.Set("include_adult", "false")
		params.Set("page", strconv.Itoa(page))
		var raw tmdbPage
		if err := s.get(ctx, "/discover/movie", params, &raw); err != nil {
			return nil, err
		}
		for _, m := range raw.Results {
			shorts[m.ID] = true
		}
		if page >= raw.TotalPages {
			break
		}
	}
	return shorts, nil
}

func sortFilmography(films []DirectedFilm) {
	sort.SliceStable(films, func(i, j int) bool {
		a, b := films[i].ReleaseDate, films[j].ReleaseDate
		if (a == "") != (b == "") {
			return a == ""
		}
		if a != b {
			return a > b
		}
		return films[i].Popularity > films[j].Popularity
	})
}
