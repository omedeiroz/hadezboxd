package services

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestSearchDirectorsKeepsOnlyDirectors(t *testing.T) {
	s, _ := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search/person" || r.URL.Query().Get("query") != "nolan" {
			t.Errorf("rota inesperada: %s", r.URL)
		}
		w.Write([]byte(`{"results":[
			{"id":525,"name":"Christopher Nolan","known_for_department":"Directing","profile_path":"/n.jpg",
			 "known_for":[{"title":"A Origem","media_type":"movie"},{"name":"Série","media_type":"tv"},
			              {"title":"Amnésia","media_type":"movie"},{"title":"Tenet","media_type":"movie"},{"title":"Dunkirk","media_type":"movie"}]},
			{"id":9,"name":"Ator Nolan","known_for_department":"Acting"},
			{"id":525,"name":"Christopher Nolan","known_for_department":"Directing"}]}`))
	})
	got, err := s.SearchDirectors(context.Background(), "nolan")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != 525 || got[0].ProfilePath != "/n.jpg" {
		t.Fatalf("resultado inesperado: %+v", got)
	}
	if want := []string{"A Origem", "Amnésia", "Tenet"}; len(got[0].KnownFor) != 3 || got[0].KnownFor[0] != want[0] || got[0].KnownFor[2] != want[2] {
		t.Fatalf("conhecido por: %v", got[0].KnownFor)
	}
}

func TestDirectorFilmographyOnlyDirectedSortedWithShorts(t *testing.T) {
	var discoverQuery string
	s, _ := testService(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/person/525":
			if r.URL.Query().Get("append_to_response") != "movie_credits" {
				t.Errorf("faltou movie_credits: %s", r.URL)
			}
			w.Write([]byte(`{"id":525,"name":"Christopher Nolan","known_for_department":"Directing","movie_credits":{"crew":[
				{"id":1,"title":"Amnésia","release_date":"2000-10-11","job":"Director"},
				{"id":1,"title":"Amnésia","release_date":"2000-10-11","job":"Screenplay"},
				{"id":2,"title":"Produzido","release_date":"2020-01-01","job":"Producer"},
				{"id":3,"title":"Odisseia","release_date":"","job":"Director"},
				{"id":4,"title":"Doodlebug","release_date":"1997-01-01","job":"Director"},
				{"id":5,"title":"Oppenheimer","release_date":"2023-07-19","job":"Director"}]}}`))
		case "/discover/movie":
			discoverQuery = r.URL.RawQuery
			w.Write([]byte(`{"page":1,"total_pages":1,"results":[{"id":4},{"id":2}]}`))
		default:
			t.Errorf("rota inesperada: %s", r.URL)
		}
	})
	got, err := s.Director(context.Background(), 525)
	if err != nil {
		t.Fatal(err)
	}
	var ids []int
	for _, f := range got.Films {
		ids = append(ids, f.ID)
	}
	if want := []int{3, 5, 1, 4}; len(ids) != 4 || ids[0] != 3 || ids[1] != 5 || ids[2] != 1 || ids[3] != 4 {
		t.Fatalf("ordem %v, esperava %v (sem data primeiro, depois do mais novo)", ids, want)
	}
	if !got.Films[3].Short || got.Films[0].Short || got.Films[1].Short {
		t.Fatalf("marcação de curtas errada: %+v", got.Films)
	}
	for _, want := range []string{"with_crew=525", "with_runtime.lte=40", "with_runtime.gte=1"} {
		if !strings.Contains(discoverQuery, want) {
			t.Fatalf("discover sem %q: %s", want, discoverQuery)
		}
	}
}

func TestDirectorStillWorksWhenShortsLookupFails(t *testing.T) {
	s, _ := testService(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/discover/movie" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Write([]byte(`{"id":7,"name":"Diretora","movie_credits":{"crew":[{"id":1,"title":"Um","release_date":"2001-01-01","job":"Director"}]}}`))
	})
	got, err := s.Director(context.Background(), 7)
	if err != nil || len(got.Films) != 1 || got.Films[0].Short {
		t.Fatalf("got %+v, err %v", got, err)
	}
}

func TestCreditsCarryDirectorIDs(t *testing.T) {
	s, _ := testService(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"crew":[{"id":10,"name":"Lana","job":"Director"},{"id":11,"name":"Lilly","job":"Director"},{"id":12,"name":"Outro","job":"Editor"}]}`))
	})
	got, err := s.Credits(context.Background(), 603)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.DirectorPeople) != 2 || got.DirectorPeople[1] != (Person{ID: 11, Name: "Lilly"}) || len(got.Directors) != 2 {
		t.Fatalf("diretores: %+v", got)
	}
}
