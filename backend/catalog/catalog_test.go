package catalog

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"hadezbox/services"
)

var now = time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC)

func TestNormalizeTitle(t *testing.T) {
	cases := map[string]string{
		"Karatê Kid":           "karate kid",
		"Karate Kid":           "karate kid",
		"+ Velozes + Furiosos": "velozes furiosos",
		"Missão: Impossível — Efeito Fallout": "missao impossivel efeito fallout",
		"Missão: Impossível - Efeito Fallout": "missao impossivel efeito fallout",
		"007 — Cassino Royale":                "007 cassino royale",
		"Lilo & Stitch":                       "lilo e stitch",
		"Lilo e Stitch":                       "lilo e stitch",
		"  Até o Último   Homem!  ":           "ate o ultimo homem",
		"Your Name.":                          "your name",
		"":                                    "",
	}
	for in, want := range cases {
		if got := NormalizeTitle(in); got != want {
			t.Errorf("NormalizeTitle(%q) = %q, esperado %q", in, got, want)
		}
	}
	if Key("Karatê Kid", 2010) == Key("Karate Kid", 1984) {
		t.Fatal("mesmo título em anos diferentes deve ser outro filme")
	}
	if Key("Seven: Os Sete Crimes Capitais", 1995) != Key("Seven - Os Sete Crimes Capitais", 1995) {
		t.Fatal("pontuação diferente não deve separar o mesmo filme")
	}
}

// fakeSearch responde como o /search/movie do TMDB, a partir de um catálogo fixo.
type fakeSearch struct {
	mu      sync.Mutex
	movies  []services.MovieSummary
	calls   int
	failFor string
}

func movie(id int, title, original string, year int) services.MovieSummary {
	y := year
	return services.MovieSummary{ID: id, Title: title, OriginalTitle: original, Year: &y, PosterPath: "/p.jpg"}
}

func (f *fakeSearch) SearchMovie(_ context.Context, query string, year int) (*services.MoviePage, error) {
	f.mu.Lock()
	f.calls++
	f.mu.Unlock()
	if f.failFor != "" && query == f.failFor {
		return nil, services.ErrRateLimited
	}
	q := NormalizeTitle(query)
	var out []services.MovieSummary
	for _, m := range f.movies {
		if !strings.Contains(NormalizeTitle(m.Title), q) && !strings.Contains(NormalizeTitle(m.OriginalTitle), q) {
			continue
		}
		if year > 0 && *m.Year != year {
			continue
		}
		out = append(out, m)
	}
	return &services.MoviePage{Page: 1, Results: out}, nil
}

func catalogFake() *fakeSearch {
	return &fakeSearch{movies: []services.MovieSummary{
		movie(9, "+ Velozes + Furiosos", "2 Fast 2 Furious", 2003),
		movie(1924, "Karatê Kid: A Hora da Verdade", "The Karate Kid", 1984),
		movie(38575, "Karatê Kid", "The Karate Kid", 2010),
		movie(807, "Seven: Os Sete Crimes Capitais", "Se7en", 1995),
		movie(146233, "Os Suspeitos", "Prisoners", 2013),
		movie(629, "Os Suspeitos", "The Usual Suspects", 1995),
		movie(10681, "Wall·E", "WALL·E", 2008),
		movie(500, "Titanic", "Titanic", 1997),
		movie(501, "Titanic", "Titanic", 1997),
		movie(272, "Batman Begins", "Batman Begins", 2005),
		movie(4553, "Matrix", "The Matrix", 1999), // estreia mundial no ano anterior ao pedido
	}}
}

func row(title string, year int) Row { return Row{Title: title, Year: year} }

func find(items []Item, line int) Item { return items[line-1] }

func TestPreviewClassifiesEachRow(t *testing.T) {
	f := catalogFake()
	no := false
	bad := 7.3
	rows := []Row{
		row("+ Velozes + Furiosos", 2003),                  // 1 encontrado (título exato)
		row("Karatê Kid", 2010),                            // 2 encontrado: o de 2010, não o de 1984
		row("Karate Kid", 1984),                            // 3 título diferente no TMDB: confirmar
		row("Seven: Os Sete Crimes Capitais", 1995),        // 4 já no diário (outro jeito de escrever)
		row("Os Suspeitos", 2013),                          // 5 encontrado: 2013 é outro filme que o do diário (1995)
		row("Titanic", 1997),                               // 6 dois filmes iguais: escolher
		row("Filme que não existe", 2001),                  // 7 não encontrado
		row("+ VELOZES + FURIOSOS", 2003),                  // 8 repete a linha 1
		row("", 2001),                                      // 9 inválido
		row("Algo", 1500),                                  // 10 ano impossível
		{Title: "Batman Begins", Year: 2005, Watched: &no}, // 11 não assistido
		{Title: "Titanic", Year: 1997, Rating: &bad},       // 12 nota inválida
		row("Matrix", 2000),                                // 13 só com 1 ano de diferença: confirmar
	}
	diary := []Existing{
		{TmdbID: 807, Title: "Seven - Os Sete Crimes Capitais", OriginalTitle: "Se7en", Year: 1995},
		{TmdbID: 629, Title: "Os Suspeitos", OriginalTitle: "The Usual Suspects", Year: 1995},
	}
	items, sum := Preview(context.Background(), f, rows, diary, now)

	want := map[int]Status{1: StatusFound, 2: StatusFound, 3: StatusAmbiguous, 4: StatusInDiary, 5: StatusFound,
		6: StatusAmbiguous, 7: StatusNotFound, 8: StatusDuplicate, 9: StatusInvalid, 10: StatusInvalid,
		11: StatusNotWatched, 12: StatusInvalid, 13: StatusAmbiguous}
	for line, st := range want {
		if got := find(items, line); got.Status != st {
			t.Errorf("linha %d (%q): status %q, esperado %q — %s", line, got.Title, got.Status, st, got.Message)
		}
	}
	if m := find(items, 2).Match; m == nil || m.TmdbID != 38575 {
		t.Fatalf("Karatê Kid 2010 deveria casar com o filme de 2010: %+v", m)
	}
	if m := find(items, 5).Match; m == nil || m.TmdbID != 146233 {
		t.Fatalf("Os Suspeitos 2013 não pode virar o de 1995 do diário: %+v", m)
	}
	if find(items, 8).SameAsLine != 1 {
		t.Fatal("a linha repetida deveria apontar para a linha 1")
	}
	if c := find(items, 6).Candidates; len(c) != 2 {
		t.Fatalf("Titanic deveria trazer os 2 candidatos para escolha: %+v", c)
	}
	if c := find(items, 13).Candidates; len(c) != 1 || c[0].TmdbID != 4553 {
		t.Fatalf("Matrix com 1 ano de diferença deveria vir como candidato a confirmar: %+v", c)
	}
	if sum.Total != len(rows) || sum.Counts[StatusFound] != 3 || sum.Counts[StatusInvalid] != 3 {
		t.Fatalf("resumo não bate com as linhas: %+v", sum)
	}
}

func TestPreviewMarksSameFilmFromDifferentLines(t *testing.T) {
	f := catalogFake()
	items, _ := Preview(context.Background(), f, []Row{row("Seven: Os Sete Crimes Capitais", 1995), row("Se7en", 1995)}, nil, now)
	if items[0].Status != StatusFound || items[1].Status != StatusDuplicate || items[1].SameAsLine != 1 {
		t.Fatalf("dois títulos para o mesmo filme: a segunda linha deveria ser repetição: %+v", items)
	}
}

func TestPreviewCandidateAlreadyInDiaryIsFlagged(t *testing.T) {
	f := catalogFake()
	diary := []Existing{{TmdbID: 500, Title: "Titanic (registrado com outro nome)", Year: 1997}}
	items, _ := Preview(context.Background(), f, []Row{row("Titanic", 1997)}, diary, now)
	if items[0].Status != StatusAmbiguous {
		t.Fatalf("esperava escolha entre os dois Titanic: %+v", items[0])
	}
	for _, c := range items[0].Candidates {
		if c.InDiary != (c.TmdbID == 500) {
			t.Fatalf("o candidato que já está no diário deveria vir marcado: %+v", c)
		}
	}
}

func TestPreviewReportsTMDBFailurePerRow(t *testing.T) {
	f := catalogFake()
	f.failFor = "Titanic"
	items, sum := Preview(context.Background(), f, []Row{row("Titanic", 1997), row("Karatê Kid", 2010)}, nil, now)
	if items[0].Status != StatusError || !strings.Contains(items[0].Message, "limitou") {
		t.Fatalf("falha do TMDB deveria aparecer na linha: %+v", items[0])
	}
	if items[1].Status != StatusFound || sum.Counts[StatusError] != 1 {
		t.Fatal("uma linha com falha não pode derrubar as outras")
	}
}

func TestPreviewDoesNotSearchWhatItAlreadyKnows(t *testing.T) {
	f := catalogFake()
	diary := []Existing{{TmdbID: 807, Title: "Seven: Os Sete Crimes Capitais", Year: 1995}}
	_, _ = Preview(context.Background(), f, []Row{row("", 0), row("Seven: Os Sete Crimes Capitais", 1995), row("Seven: Os Sete Crimes Capitais", 1995)}, diary, now)
	if f.calls != 0 {
		t.Fatalf("inválidos, repetidos e já no diário não precisam de consulta ao TMDB; houve %d", f.calls)
	}
}

// longBlind imita o TMDB não achando títulos traduzidos longos pela frase inteira.
type longBlind struct{ *fakeSearch }

func (l longBlind) SearchMovie(ctx context.Context, query string, year int) (*services.MoviePage, error) {
	if len(strings.Fields(query)) > 3 {
		return &services.MoviePage{Page: 1}, nil
	}
	return l.fakeSearch.SearchMovie(ctx, query, year)
}

func TestPreviewRetriesLongTitleWithFirstWords(t *testing.T) {
	f := catalogFake()
	f.movies = append(f.movies,
		movie(38, "Brilho Eterno de uma Mente sem Lembranças", "Eternal Sunshine of the Spotless Mind", 2004),
		movie(77, "Brilho Eterno de Outro Filme Qualquer", "Other", 2004),
		movie(78, "Brilho Eterno de uma Mente sem Lembranças", "Remake", 2030),
	)
	items, _ := Preview(context.Background(), longBlind{f}, []Row{
		row("Brilho Eterno de uma Mente sem Lembranças", 2004),
		row("Brilho Eterno de um Filme que Não Existe", 2004),
	}, nil, time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))

	if items[0].Status != StatusFound || items[0].Match == nil || items[0].Match.TmdbID != 38 {
		t.Fatalf("título longo deveria ser achado pelas primeiras palavras: %+v", items[0])
	}
	if items[1].Status != StatusAmbiguous {
		t.Fatalf("parecido não é o mesmo filme: precisa de confirmação, veio %s", items[1].Status)
	}
	for _, c := range items[1].Candidates {
		if c.Year != 2004 || c.ExactTitle {
			t.Fatalf("candidato fora do ano ou marcado como exato: %+v", c)
		}
	}
	if shortQuery("Toy Story") != "" || shortQuery("O Poderoso Chefão") != "" {
		t.Fatal("títulos curtos não devem ser encurtados")
	}
}
