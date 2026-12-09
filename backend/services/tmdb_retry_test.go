package services

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func testService(t *testing.T, handler http.HandlerFunc) (*TMDBService, *[]time.Duration) {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	s := NewTMDBService("token-de-teste")
	s.baseURL = srv.URL
	waits := &[]time.Duration{}
	s.sleep = func(_ context.Context, d time.Duration) error {
		*waits = append(*waits, d)
		return nil
	}
	return s, waits
}

const pageJSON = `{"page":1,"total_pages":1,"total_results":1,"results":[{"id":1,"title":"Filme","release_date":"2001-01-01"}]}`

func TestRetriesAfterRateLimitRespectingRetryAfter(t *testing.T) {
	var calls atomic.Int32
	s, waits := testService(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "2")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		}
		w.Write([]byte(pageJSON))
	})
	page, err := s.SearchMovie(context.Background(), "Filme", 2001)
	if err != nil || len(page.Results) != 1 {
		t.Fatalf("deveria ter conseguido na segunda tentativa: %v", err)
	}
	if calls.Load() != 2 || len(*waits) != 1 || (*waits)[0] != 2*time.Second {
		t.Fatalf("esperava 2 chamadas e uma espera de 2s (Retry-After): %d chamadas, esperas %v", calls.Load(), *waits)
	}
}

func TestRetryWaitIsCapped(t *testing.T) {
	s, waits := testService(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Retry-After", "120")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	_, err := s.SearchMovie(context.Background(), "Filme", 0)
	if !errors.Is(err, ErrRateLimited) {
		t.Fatalf("depois das tentativas deveria devolver ErrRateLimited: %v", err)
	}
	if len(*waits) != maxAttempts-1 {
		t.Fatalf("esperava %d esperas, houve %v", maxAttempts-1, *waits)
	}
	for _, w := range *waits {
		if w > maxRetryWait {
			t.Fatalf("espera de %v passou do limite %v", w, maxRetryWait)
		}
	}
}

func TestRetriesTemporaryFailureButNotNotFound(t *testing.T) {
	var calls atomic.Int32
	s, _ := testService(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		w.Write([]byte(pageJSON))
	})
	if _, err := s.SearchMovie(context.Background(), "Filme", 0); err != nil || calls.Load() != 3 {
		t.Fatalf("falha temporária deveria ser tentada de novo: %v (%d chamadas)", err, calls.Load())
	}

	calls.Store(0)
	s404, _ := testService(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	})
	if _, err := s404.Details(context.Background(), 1); !errors.Is(err, ErrNotFound) || calls.Load() != 1 {
		t.Fatalf("404 não deve ser repetido: %v (%d chamadas)", err, calls.Load())
	}
}

func TestSearchMovieSendsYearOnlyWhenKnown(t *testing.T) {
	var got []string
	s, _ := testService(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.URL.Query().Get("primary_release_year"))
		w.Write([]byte(pageJSON))
	})
	_, _ = s.SearchMovie(context.Background(), "A", 1999)
	_, _ = s.SearchMovie(context.Background(), "B", 0)
	if len(got) != 2 || got[0] != "1999" || got[1] != "" {
		t.Fatalf("parâmetro de ano: %v", got)
	}
}
