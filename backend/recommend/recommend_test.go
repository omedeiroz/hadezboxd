package recommend

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"hadezbox/services"
)

// ---------- Catálogo falso ----------

var testNow = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)

var ptGenres = []services.Genre{
	{ID: GenreAction, Name: "Ação"}, {ID: GenreAdventure, Name: "Aventura"}, {ID: GenreAnimation, Name: "Animação"},
	{ID: GenreComedy, Name: "Comédia"}, {ID: GenreCrime, Name: "Crime"}, {ID: GenreDrama, Name: "Drama"},
	{ID: GenreFamily, Name: "Família"}, {ID: GenreFantasy, Name: "Fantasia"}, {ID: GenreHistory, Name: "História"},
	{ID: GenreHorror, Name: "Terror"}, {ID: GenreMystery, Name: "Mistério"}, {ID: GenreRomance, Name: "Romance"},
	{ID: GenreSciFi, Name: "Ficção científica"}, {ID: GenreThriller, Name: "Thriller"}, {ID: GenreWar, Name: "Guerra"},
	{ID: GenreMusic, Name: "Música"}, {ID: GenreWestern, Name: "Faroeste"},
}

func genreName(id int) string {
	for _, g := range ptGenres {
		if g.ID == id {
			return g.Name
		}
	}
	return ""
}

type fakeSource struct {
	movies  []*services.MovieDetails
	byID    map[int]*services.MovieDetails
	details atomic.Int64 // quantas consultas de detalhes (concorrentes)
}

// newCatalog monta 300 filmes variados: gêneros, décadas, votos, durações, diretores, idiomas.
func newCatalog() *fakeSource {
	combos := [][]int{
		{GenreCrime, GenreThriller}, {GenreComedy}, {GenreComedy, GenreRomance}, {GenreDrama},
		{GenreHorror}, {GenreHorror, GenreThriller}, {GenreAction, GenreAdventure}, {GenreAnimation, GenreFamily},
		{GenreSciFi, GenreDrama}, {GenreMystery, GenreCrime}, {GenreRomance, GenreDrama}, {GenreWar, GenreHistory},
		{GenreFantasy, GenreAdventure}, {GenreMusic, GenreComedy}, {GenreWestern},
	}
	years := []int{1931, 1946, 1957, 1962, 1974, 1983, 1994, 1999, 2004, 2009, 2013, 2016, 2019, 2022, 2025}
	langs := []string{"en", "en", "en", "fr", "ja", "ko", "it", "es", "pt", "en"}
	f := &fakeSource{byID: map[int]*services.MovieDetails{}}
	for i := 0; i < 300; i++ {
		ids := combos[i%len(combos)]
		year := years[(i/len(combos)+i)%len(years)]
		votes := []int{60, 400, 1200, 5000, 25000}[(i*7)%5]
		avg := []float64{6.1, 6.8, 7.3, 7.9, 8.4}[(i*3)%5]
		runtime := 80 + (i*13)%95 // 80..174
		names := []string{}
		for _, id := range ids {
			names = append(names, genreName(id))
		}
		y := year
		rt := runtime
		m := &services.MovieDetails{
			MovieSummary: services.MovieSummary{
				ID: 1000 + i, Title: fmt.Sprintf("Filme %d", i), OriginalLanguage: langs[i%len(langs)],
				ReleaseDate: fmt.Sprintf("%d-06-15", year), Year: &y, PosterPath: "/p.jpg", Overview: "Sinopse.",
				GenreIDs: ids, VoteAverage: avg, VoteCount: votes, Popularity: float64(5 + (i*37)%400),
			},
			Genres: names, Runtime: &rt, Directors: []string{fmt.Sprintf("Diretor %d", i%25)},
			Cast: []string{fmt.Sprintf("Ator %d", i%40), fmt.Sprintf("Ator %d", (i+7)%40)}, Countries: []string{"US"},
		}
		m.Director = m.Directors[0]
		f.movies = append(f.movies, m)
		f.byID[m.ID] = m
	}
	return f
}

func (f *fakeSource) Genres(context.Context) ([]services.Genre, error) { return ptGenres, nil }

func (f *fakeSource) Details(_ context.Context, id int) (*services.MovieDetails, error) {
	f.details.Add(1)
	if m, ok := f.byID[id]; ok {
		return m, nil
	}
	return nil, services.ErrNotFound
}

func (f *fakeSource) Discover(_ context.Context, p services.DiscoverParams) (*services.MoviePage, error) {
	var out []services.MovieSummary
	for _, m := range f.movies {
		if intersects(m.GenreIDs, p.WithoutGenres) {
			continue
		}
		if len(p.WithGenres) > 0 && !intersects(m.GenreIDs, p.WithGenres) {
			continue
		}
		if (p.ReleasedFrom != "" && m.ReleaseDate < p.ReleasedFrom) || (p.ReleasedTo != "" && m.ReleaseDate > p.ReleasedTo) {
			continue
		}
		// O /discover real também pode devolver filmes sem duração; quem filtra é o sorteio.
		if m.Runtime == nil {
			// sem duração conhecida: passa pelo discover e precisa ser barrado nos detalhes
		} else if (p.RuntimeMin > 0 && *m.Runtime < p.RuntimeMin) || (p.RuntimeMax > 0 && *m.Runtime > p.RuntimeMax) {
			continue
		}
		if (p.VoteCountMin > 0 && m.VoteCount < p.VoteCountMin) || (p.VoteCountMax > 0 && m.VoteCount > p.VoteCountMax) {
			continue
		}
		if p.VoteAvgMin > 0 && m.VoteAverage < p.VoteAvgMin {
			continue
		}
		if p.WithLanguage != "" && m.OriginalLanguage != p.WithLanguage {
			continue
		}
		out = append(out, m.MovieSummary)
	}
	const perPage = 20
	page := max(1, p.Page)
	start := (page - 1) * perPage
	if start >= len(out) {
		return &services.MoviePage{Page: page, Results: []services.MovieSummary{}}, nil
	}
	return &services.MoviePage{Page: page, Results: out[start:min(start+perPage, len(out))]}, nil
}

// ---------- Ajudantes ----------

func runPicks(t *testing.T, src *fakeSource, in Input, n int) []*Result {
	t.Helper()
	rec := New(src)
	out := make([]*Result, 0, n)
	for i := 0; i < n; i++ {
		in := in
		in.Now = testNow
		in.Rand = rand.New(rand.NewPCG(uint64(i+1), uint64(i*31+7)))
		res, err := rec.Pick(context.Background(), in)
		if err != nil {
			t.Fatalf("sorteio %d falhou: %v", i, err)
		}
		out = append(out, res)
	}
	return out
}

func share(results []*Result, pred func(*services.MovieDetails) bool) float64 {
	n := 0
	for _, r := range results {
		if pred(r.Movie) {
			n++
		}
	}
	return float64(n) / float64(len(results))
}

func hasGenre(ids ...int) func(*services.MovieDetails) bool {
	return func(m *services.MovieDetails) bool { return intersects(m.GenreIDs, ids) }
}

func entryFrom(m *services.MovieDetails, rating float64, liked bool) Entry {
	return Entry{TmdbID: m.ID, Title: m.Title, Genres: m.Genres, Director: m.Director, Year: *m.Year, Rating: rating, Liked: liked}
}

// crimeFan: curte crime/suspense (nota 5), avalia mal comédia (nota 1).
func crimeFan(src *fakeSource) []Entry {
	var entries []Entry
	crime, comedy := 0, 0
	for _, m := range src.movies {
		switch {
		case crime < 10 && slices.Equal(m.GenreIDs, []int{GenreCrime, GenreThriller}):
			entries = append(entries, entryFrom(m, 5, true))
			crime++
		case comedy < 4 && slices.Equal(m.GenreIDs, []int{GenreComedy}):
			entries = append(entries, entryFrom(m, 1, false))
			comedy++
		}
	}
	return entries
}

// ---------- 1. Histórico guia a recomendação ----------

func TestHistoryDrivesRecommendations(t *testing.T) {
	src := newCatalog()
	fan := runPicks(t, src, Input{Entries: crimeFan(src)}, 300)
	newbie := runPicks(t, src, Input{}, 300)

	crimeFan := share(fan, hasGenre(GenreCrime, GenreThriller, GenreMystery))
	crimeNew := share(newbie, hasGenre(GenreCrime, GenreThriller, GenreMystery))
	if crimeFan < crimeNew+0.15 {
		t.Fatalf("fã de crime deveria receber bem mais crime/suspense: fã=%.2f novo=%.2f", crimeFan, crimeNew)
	}
	pureComedy := func(m *services.MovieDetails) bool { return slices.Equal(m.GenreIDs, []int{GenreComedy}) }
	if c1, c2 := share(fan, pureComedy), share(newbie, pureComedy); c1 > c2 {
		t.Fatalf("quem avalia mal comédia não deveria receber mais comédia: fã=%.2f novo=%.2f", c1, c2)
	}
	t.Logf("crime/suspense: fã %.0f%% x novo %.0f%%", crimeFan*100, crimeNew*100)
}

// ---------- 2. Usuário novo ----------

func TestNewUserCanPick(t *testing.T) {
	results := runPicks(t, newCatalog(), Input{}, 50)
	for _, r := range results {
		if r.Movie == nil || r.Summary == "" {
			t.Fatal("usuário novo deveria receber filme e explicação")
		}
		for _, reason := range append([]string{r.Summary}, r.Reasons...) {
			if strings.Contains(reason, "você curtiu") || strings.Contains(reason, "o mesmo de") || strings.Contains(reason, "do seu diário que você curtiu") {
				t.Fatalf("explicação inventou gosto para usuário sem histórico: %q", reason)
			}
		}
		if r.Mode != "profile" {
			t.Fatalf("sem respostas, o modo deveria ser \"profile\", veio %q", r.Mode)
		}
	}
	if !slices.ContainsFunc(results[0].Reasons, func(s string) bool { return strings.Contains(s, "poucas notas") }) {
		t.Fatalf("deveria explicar que há pouco histórico: %v", results[0].Reasons)
	}
	if share(results, func(*services.MovieDetails) bool { return true }) != 1 {
		t.Fatal("todos os sorteios deveriam ter filme")
	}
}

// ---------- 3. Assistidos e favoritos nunca são sorteados ----------

func TestWatchedAndFavoritesNeverPicked(t *testing.T) {
	src := newCatalog()
	var entries []Entry
	excluded := map[int]bool{}
	for i, m := range src.movies {
		if i%3 != 0 { // 2/3 do catálogo já assistido
			entries = append(entries, entryFrom(m, 0, false))
			excluded[m.ID] = true
		}
	}
	favorites := []int{src.movies[0].ID, src.movies[3].ID}
	for _, id := range favorites {
		excluded[id] = true
	}
	for _, r := range runPicks(t, src, Input{Entries: entries, Favorites: favorites}, 200) {
		if excluded[r.Movie.ID] {
			t.Fatalf("sorteou %d, que já está no diário ou nos favoritos", r.Movie.ID)
		}
	}
}

// ---------- 4. Gênero evitado nunca aparece ----------

func TestAvoidedGenresNeverPicked(t *testing.T) {
	src := newCatalog()
	avoid := []int{GenreHorror, GenreThriller, GenreComedy}
	in := Input{Entries: crimeFan(src), Answers: Answers{Avoid: avoid, Mood: "terror"}}
	for _, r := range runPicks(t, src, in, 200) {
		if intersects(r.Movie.GenreIDs, avoid) {
			t.Fatalf("sorteou %s com gênero evitado: %v", r.Movie.Title, r.Movie.Genres)
		}
	}
}

// Duração pedida é restrição: nunca passa do limite nem aceita duração desconhecida.
func TestRuntimeIsHardConstraint(t *testing.T) {
	src := newCatalog()
	src.movies[1].Runtime = nil // duração desconhecida
	for _, r := range runPicks(t, src, Input{Answers: Answers{Time: "short"}}, 150) {
		if r.Movie.Runtime == nil || *r.Movie.Runtime > 90 {
			t.Fatalf("pediu até 90 min e veio %v", r.Movie.Runtime)
		}
	}
	for _, r := range runPicks(t, src, Input{Answers: Answers{Time: "long"}}, 100) {
		if r.Movie.Runtime == nil || *r.Movie.Runtime <= 120 {
			t.Fatalf("pediu mais de 120 min e veio %v", r.Movie.Runtime)
		}
	}
}

// ---------- 5, 6, 7. Preferências de época ----------

func isModern(m *services.MovieDetails) bool {
	return *m.Year >= testNow.Year()-DefaultConfig.ModernYears
}
func isOld(m *services.MovieDetails) bool {
	return *m.Year <= testNow.Year()-DefaultConfig.ClassicMinAge
}
func isAcclaimedClassic(m *services.MovieDetails) bool {
	return isOld(m) && m.VoteCount >= DefaultConfig.AcclaimedMinVotes && m.VoteAverage >= DefaultConfig.AcclaimedMinRating
}

func TestModernPreferencePrioritizesWithoutExcluding(t *testing.T) {
	src := newCatalog()
	all := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "all"}}, 400)
	modern := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "modern"}}, 400)
	mAll, mModern := share(all, isModern), share(modern, isModern)
	if mModern < mAll+0.1 {
		t.Fatalf("\"priorizar modernos\" deveria aumentar os modernos: todas=%.2f modernos=%.2f", mAll, mModern)
	}
	t.Logf("sem histórico — modernos: todas as épocas %.0f%% x priorizar modernos %.0f%%", mAll*100, mModern*100)

	// Não exclui: para quem já mostrou gostar de filmes antigos de guerra, o mesmo perfil
	// "priorizar modernos" ainda traz antigos quando eles são os mais compatíveis.
	var entries []Entry
	for _, m := range src.movies {
		if len(entries) < 8 && isOld(m) && slices.Equal(m.GenreIDs, []int{GenreWar, GenreHistory}) {
			entries = append(entries, entryFrom(m, 5, true))
		}
	}
	oldFan := runPicks(t, src, Input{Entries: entries, Prefs: EraPrefs{Mode: "modern"}}, 400)
	if share(oldFan, isOld) == 0 {
		t.Fatal("\"priorizar modernos\" não pode excluir os antigos")
	}
	if share(oldFan, isModern) <= share(runPicks(t, src, Input{Entries: entries, Prefs: EraPrefs{Mode: "all"}}, 400), isModern) {
		t.Fatal("mesmo com gosto por antigos, \"priorizar modernos\" deveria aumentar os modernos")
	}
	t.Logf("fã de guerra antiga com \"priorizar modernos\": antigos %.0f%%, modernos %.0f%%", share(oldFan, isOld)*100, share(oldFan, isModern)*100)
}

func TestClassicsPreferenceFavorsAcclaimedOld(t *testing.T) {
	src := newCatalog()
	all := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "all"}}, 400)
	classics := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "classics"}}, 400)
	cAll, cClassics := share(all, isAcclaimedClassic), share(classics, isAcclaimedClassic)
	if cClassics < cAll+0.1 {
		t.Fatalf("\"priorizar clássicos\" deveria favorecer clássicos reconhecidos: todas=%.2f clássicos=%.2f", cAll, cClassics)
	}
	t.Logf("clássicos reconhecidos: todas %.0f%% x priorizar clássicos %.0f%%", cAll*100, cClassics*100)
}

func TestAllErasIsNeutral(t *testing.T) {
	s := &scorer{cfg: DefaultConfig, taste: BuildTaste(nil, nil), prefs: EraPrefs{Mode: "all"}, now: testNow}
	var scores []float64
	for _, year := range []int{1931, 1957, 1974, 1999, 2013, 2025} {
		c := &candidate{year: year, MovieSummary: services.MovieSummary{VoteCount: 30000, VoteAverage: 8.5}}
		scores = append(scores, s.eraScore(c))
	}
	for _, v := range scores {
		if v != scores[0] {
			t.Fatalf("\"todas as épocas\" deu notas diferentes por década: %v", scores)
		}
	}
	// Antigo não é automaticamente clássico: precisa de reconhecimento (votos e nota).
	s.prefs.Mode = "classics"
	obscureOld := &candidate{year: 1950, MovieSummary: services.MovieSummary{VoteCount: 80, VoteAverage: 6.2}}
	acclaimedOld := &candidate{year: 1950, MovieSummary: services.MovieSummary{VoteCount: 9000, VoteAverage: 8.3}}
	if s.eraScore(acclaimedOld) <= s.eraScore(obscureOld) {
		t.Fatal("clássico reconhecido deveria valer mais que um filme apenas antigo")
	}
}

func TestStrictYearRangeIsRespected(t *testing.T) {
	prefs := EraPrefs{Mode: "custom", YearFrom: 1970, YearTo: 1999, YearStrict: true}
	for _, r := range runPicks(t, newCatalog(), Input{Prefs: prefs, Answers: Answers{Surprise: true}}, 120) {
		if *r.Movie.Year < 1970 || *r.Movie.Year > 1999 {
			t.Fatalf("intervalo obrigatório 1970–1999 violado: %d", *r.Movie.Year)
		}
	}
}

// ---------- 8. Surpreenda-me ----------

func TestSurpriseWorksWithoutAnswersAndKeepsProfile(t *testing.T) {
	src := newCatalog()
	entries := crimeFan(src)
	watched := map[int]bool{}
	for _, e := range entries {
		watched[e.TmdbID] = true
	}
	in := Input{Entries: entries, Answers: Answers{Surprise: true, Mood: "romance", Time: "short"}}
	results := runPicks(t, src, in, 150)
	for _, r := range results {
		if r.Mode != "surprise" {
			t.Fatalf("modo deveria ser surprise, veio %q", r.Mode)
		}
		if watched[r.Movie.ID] {
			t.Fatal("Surpreenda-me sorteou um filme já assistido")
		}
		// Descoberta não vira "o que a pessoa avalia mal": nada de comédia pura (nota 1 no diário).
		if slices.Equal(r.Movie.GenreIDs, []int{GenreComedy}) {
			t.Fatalf("Surpreenda-me sorteou comédia pura para quem dá nota 1 a comédias: %s", r.Movie.Title)
		}
	}
	// Mais descoberta: gêneros fora do crime/suspense aparecem mais do que no sorteio pelo perfil.
	profile := runPicks(t, src, Input{Entries: entries}, 150)
	notCrime := func(m *services.MovieDetails) bool { return !intersects(m.GenreIDs, []int{GenreCrime, GenreThriller}) }
	if share(results, notCrime) < share(profile, notCrime) {
		t.Fatalf("Surpreenda-me deveria trazer mais descoberta: surpresa=%.2f perfil=%.2f", share(results, notCrime), share(profile, notCrime))
	}
}

// ---------- 9. Sortear outro ----------

func TestDrawAnotherAvoidsRepeatAndKeepsAnswers(t *testing.T) {
	src := newCatalog()
	answers := Answers{Mood: "terror", Time: "medium"}
	rec := New(src)
	// Quantos filmes do catálogo atendem às respostas (com votos suficientes para as buscas).
	eligible := 0
	for _, m := range src.movies {
		if intersects(m.GenreIDs, Moods["terror"].Genres) && *m.Runtime >= 90 && *m.Runtime <= 120 && m.VoteCount >= 200 {
			eligible++
		}
	}
	t.Logf("%d filmes atendem às respostas", eligible)
	recent := []int{}
	for i := 0; i < 40; i++ {
		res, err := rec.Pick(context.Background(), Input{Answers: answers, Recent: recent, Now: testNow, Rand: rand.New(rand.NewPCG(uint64(i), 99))})
		if err != nil {
			t.Fatal(err)
		}
		if len(recent) > 0 && res.Movie.ID == recent[0] {
			t.Fatalf("sorteio %d repetiu o anterior", i)
		}
		// Enquanto sobrar ao menos metade das opções sem sortear, nenhum recente pode voltar.
		if len(recent) < eligible/2 && slices.Contains(recent, res.Movie.ID) {
			t.Fatalf("sorteio %d repetiu um recente havendo outras opções", i)
		}
		if !intersects(res.Movie.GenreIDs, Moods["terror"].Genres) || *res.Movie.Runtime < 90 || *res.Movie.Runtime > 120 {
			t.Fatalf("sorteio %d não manteve as respostas: %v %d min", i, res.Movie.Genres, *res.Movie.Runtime)
		}
		recent = append([]int{res.Movie.ID}, recent...)
	}
}

// ---------- 12. Sem candidatos: explica e sugere o que flexibilizar ----------

func TestNoCandidatesOffersFlexibility(t *testing.T) {
	src := newCatalog()
	rec := New(src)
	everyGenre := []int{}
	for _, g := range ptGenres {
		everyGenre = append(everyGenre, g.ID)
	}
	_, err := rec.Pick(context.Background(), Input{Now: testNow, Answers: Answers{Avoid: everyGenre, Time: "short"}})
	var none *NoCandidatesError
	if !errors.As(err, &none) {
		t.Fatalf("esperava NoCandidatesError, veio %v", err)
	}
	if !slices.Contains(none.Suggestions, "avoid") || !slices.Contains(none.Suggestions, "time") || !strings.Contains(none.Error(), "flexibilizar") {
		t.Fatalf("deveria sugerir flexibilizar gêneros e duração: %+v (%s)", none, none.Error())
	}

	_, err = rec.Pick(context.Background(), Input{Now: testNow, Prefs: EraPrefs{Mode: "custom", YearFrom: 1890, YearTo: 1900, YearStrict: true}})
	if !errors.As(err, &none) || !slices.Contains(none.Suggestions, "era_strict") {
		t.Fatalf("intervalo obrigatório sem filmes deveria sugerir flexibilizar a época: %v", err)
	}
}

// Preferência do momento sem candidatos é flexibilizada — e avisada, nunca ignorada em silêncio.
func TestSoftPreferencesAreRelaxedWithNotice(t *testing.T) {
	src := newCatalog()
	// Faroeste moderno não existe no catálogo de teste? Garante: tira os faroestes recentes.
	for _, m := range src.movies {
		if slices.Contains(m.GenreIDs, GenreWestern) && *m.Year >= 2000 {
			m.GenreIDs = []int{GenreDrama}
			m.Genres = []string{"Drama"}
		}
	}
	res := runPicks(t, src, Input{Answers: Answers{Mood: "acao", Era: "modern", Intensity: "light"}}, 1)[0]
	if len(res.Relaxed) == 0 {
		t.Fatalf("ação leve e moderna não existe no catálogo: deveria avisar o que foi flexibilizado (%+v)", res)
	}
}

// ---------- 13. Explicação coerente com os dados ----------

func TestExplanationReflectsRealData(t *testing.T) {
	src := newCatalog()
	entries := crimeFan(src)
	directors := map[string]bool{}
	for _, e := range entries {
		directors[e.Director] = true
	}
	results := runPicks(t, src, Input{Entries: entries, Answers: Answers{Mood: "suspense"}}, 120)
	sawDirector := false
	for _, r := range results {
		for _, reason := range r.Reasons {
			if strings.HasPrefix(reason, "Direção de ") {
				name := strings.TrimPrefix(reason, "Direção de ")
				name = name[:strings.Index(name, ", o mesmo de")]
				if !directors[name] {
					t.Fatalf("explicação citou diretor que não está no diário: %q", reason)
				}
				sawDirector = true
			}
			if strings.HasPrefix(reason, "Você pediu suspense") && !intersects(r.Movie.GenreIDs, Moods["suspense"].Genres) {
				t.Fatalf("disse que atende ao clima pedido, mas os gêneros são %v", r.Movie.Genres)
			}
			if strings.Contains(reason, "do seu diário que você curtiu") {
				genre := strings.SplitN(reason, ":", 2)[0]
				if !slices.Contains(r.Movie.Genres, genre) {
					t.Fatalf("citou o gênero %q, que o filme não tem (%v)", genre, r.Movie.Genres)
				}
			}
		}
	}
	if !sawDirector {
		t.Log("nenhum sorteio caiu num diretor do diário (aceitável, só não exercitou essa frase)")
	}
	// Sem pedir clima, nenhuma frase diz "você pediu".
	for _, r := range runPicks(t, src, Input{Entries: entries}, 60) {
		if strings.Contains(r.Summary, "você pediu") || slices.ContainsFunc(r.Reasons, func(s string) bool { return strings.HasPrefix(s, "Você pediu") }) {
			t.Fatalf("explicação diz que algo foi pedido sem nenhuma resposta: %q %v", r.Summary, r.Reasons)
		}
	}
}
