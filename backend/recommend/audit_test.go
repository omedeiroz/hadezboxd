package recommend

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"hadezbox/services"
)

// Testes da auditoria: cada sinal de gosto e cada resposta precisa mudar a nota de verdade.

func newScorer(entries []Entry, prefs EraPrefs, a Answers) *scorer {
	names := map[int]string{}
	for _, g := range ptGenres {
		names[g.ID] = g.Name
	}
	return &scorer{cfg: DefaultConfig, taste: BuildTaste(entries, nil), prefs: prefs, answers: a, now: testNow,
		recentGenres: map[string]int{}, genreNames: names}
}

func cand(id int, year int, genreIDs []int, director string, votes int, avg float64) *candidate {
	names := []string{}
	for _, g := range genreIDs {
		names = append(names, genreName(g))
	}
	y := year
	sum := services.MovieSummary{ID: id, Title: "X", GenreIDs: genreIDs, VoteCount: votes, VoteAverage: avg, OriginalLanguage: "en", Year: &y}
	return &candidate{MovieSummary: sum, year: year, genres: names,
		details: &services.MovieDetails{MovieSummary: sum, Genres: names, Directors: []string{director}, Director: director}}
}

// Diretor recorrente e década preferida aumentam a afinidade, com o motivo na explicação.
func TestDirectorAndDecadeShapeAffinity(t *testing.T) {
	var entries []Entry
	for i := 0; i < 3; i++ {
		entries = append(entries, Entry{TmdbID: 900 + i, Title: []string{"A", "B", "C"}[i], Genres: []string{"Drama"},
			Director: "Diretora X", Year: 1974 + i, Rating: 5, Liked: true})
	}
	s := newScorer(entries, EraPrefs{Mode: "all"}, Answers{})
	same := cand(1, 1976, []int{GenreDrama}, "Diretora X", 3000, 7.8)
	other := cand(2, 2016, []int{GenreDrama}, "Outro Diretor", 3000, 7.8)
	s.scoreAffinity(same)
	s.scoreAffinity(other)
	if same.affinity <= other.affinity {
		t.Fatalf("mesma diretora e década deveriam valer mais: %.3f x %.3f", same.affinity, other.affinity)
	}
	if !slices.ContainsFunc(same.tasteReasons, func(r reason) bool { return strings.HasPrefix(r.detail, "Direção de Diretora X") }) {
		t.Fatalf("a explicação deveria citar a diretora: %+v", same.tasteReasons)
	}
	if slices.ContainsFunc(other.tasteReasons, func(r reason) bool { return strings.HasPrefix(r.detail, "Direção de") }) {
		t.Fatal("citou direção para um diretor que não está no diário")
	}
}

// Notas baixas puxam o gênero para baixo; notas altas, para cima.
func TestRatingsSetGenreDirection(t *testing.T) {
	entries := []Entry{
		{TmdbID: 1, Genres: []string{"Terror"}, Rating: 1}, {TmdbID: 2, Genres: []string{"Terror"}, Rating: 1.5},
		{TmdbID: 3, Genres: []string{"Romance"}, Rating: 5}, {TmdbID: 4, Genres: []string{"Romance"}, Rating: 4.5},
	}
	taste := BuildTaste(entries, nil)
	horror, romance, unknown := taste.genreAffinity([]string{"Terror"}), taste.genreAffinity([]string{"Romance"}), taste.genreAffinity([]string{"Faroeste"})
	if !(horror < unknown && unknown < romance) {
		t.Fatalf("esperava terror < desconhecido < romance: %.2f %.2f %.2f", horror, unknown, romance)
	}
}

// Favorito do perfil que nunca foi registrado no diário também conta como gosto (e nunca é sorteado).
func TestUnloggedFavoritesShapeTaste(t *testing.T) {
	src := newCatalog()
	var favorites []int
	for _, m := range src.movies {
		if len(favorites) < 4 && slices.Equal(m.GenreIDs, []int{GenreWar, GenreHistory}) {
			favorites = append(favorites, m.ID)
		}
	}
	war := hasGenre(GenreWar)
	fan := runPicks(t, src, Input{Favorites: favorites}, 200)
	newbie := runPicks(t, src, Input{}, 200)
	if share(fan, war) < share(newbie, war)+0.1 {
		t.Fatalf("favoritos de guerra deveriam puxar filmes de guerra: favoritos=%.2f novo=%.2f", share(fan, war), share(newbie, war))
	}
	for _, r := range fan {
		if slices.Contains(favorites, r.Movie.ID) {
			t.Fatalf("sorteou um favorito: %s", r.Movie.Title)
		}
	}
	t.Logf("guerra: com 4 favoritos fora do diário %.0f%% x sem histórico %.0f%%", share(fan, war)*100, share(newbie, war)*100)
}

// Intensidade e descoberta mudam a nota de contexto.
func TestAnswersChangeContextScore(t *testing.T) {
	heavy := cand(1, 2010, []int{GenreHorror}, "D", 3000, 7.0)
	light := cand(2, 2010, []int{GenreComedy}, "D", 3000, 7.0)
	s := newScorer(nil, EraPrefs{Mode: "all"}, Answers{Intensity: "heavy"})
	s.scoreContext(heavy)
	s.scoreContext(light)
	if heavy.context <= light.context {
		t.Fatalf("pediu pesado: terror deveria ganhar de comédia (%.2f x %.2f)", heavy.context, light.context)
	}

	acclaimed := cand(3, 2010, []int{GenreDrama}, "D", 20000, 8.4)
	obscure := cand(4, 2010, []int{GenreDrama}, "D", 120, 7.1)
	s = newScorer(nil, EraPrefs{Mode: "all"}, Answers{Discover: "acclaimed"})
	s.scoreContext(acclaimed)
	s.scoreContext(obscure)
	if acclaimed.context <= obscure.context {
		t.Fatal("pediu aclamado: o aclamado deveria ganhar")
	}
	s = newScorer(nil, EraPrefs{Mode: "all"}, Answers{Discover: "obscure"})
	s.scoreContext(acclaimed)
	s.scoreContext(obscure)
	if obscure.context <= acclaimed.context {
		t.Fatal("pediu pouco conhecido: o pouco conhecido deveria ganhar")
	}

	// No sorteio inteiro: pedir "leve" aumenta os leves.
	src := newCatalog()
	isLight := func(m *services.MovieDetails) bool { return intensityOf(m.GenreIDs) == "light" }
	base := runPicks(t, src, Input{}, 150)
	asked := runPicks(t, src, Input{Answers: Answers{Intensity: "light"}}, 150)
	if share(asked, isLight) < share(base, isLight)+0.3 {
		t.Fatalf("pedir leve deveria trazer mais leves: %.2f x %.2f", share(asked, isLight), share(base, isLight))
	}
}

// A época respondida hoje substitui a preferência do perfil neste sorteio (sem alterá-la).
func TestTemporaryEraOverridesProfile(t *testing.T) {
	s := newScorer(nil, EraPrefs{Mode: "classics"}, Answers{Era: "modern"})
	if v := s.eraScore(cand(1, 2020, []int{GenreDrama}, "D", 100, 7)); v != 0.5 {
		t.Fatalf("com época respondida hoje, a do perfil deveria ficar neutra; veio %.2f", v)
	}

	src := newCatalog()
	modern := func(m *services.MovieDetails) bool { return isModern(m) }
	profileOnly := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "modern"}}, 200)
	anyToday := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "modern"}, Answers: Answers{Era: "any"}}, 200)
	if share(anyToday, modern) > share(profileOnly, modern)-0.2 {
		t.Fatalf("\"qualquer época\" hoje deveria tirar a prioridade de modernos do perfil: %.2f x %.2f",
			share(anyToday, modern), share(profileOnly, modern))
	}
	classicToday := runPicks(t, src, Input{Prefs: EraPrefs{Mode: "modern"}, Answers: Answers{Era: "classic"}}, 200)
	if share(classicToday, isOld) < 0.9 {
		t.Fatalf("pediu clássico hoje: deveriam vir antigos mesmo com perfil moderno (%.2f)", share(classicToday, isOld))
	}
	// Intervalo obrigatório continua valendo mesmo com época respondida hoje.
	strict := EraPrefs{Mode: "custom", YearFrom: 1990, YearTo: 2005, YearStrict: true}
	for _, r := range runPicks(t, src, Input{Prefs: strict, Answers: Answers{Era: "classic"}}, 60) {
		if *r.Movie.Year < 1990 || *r.Movie.Year > 2005 {
			t.Fatalf("época de hoje furou o intervalo obrigatório: %d", *r.Movie.Year)
		}
	}
	t.Logf("modernos: perfil moderno %.0f%% x hoje qualquer época %.0f%%; antigos ao pedir clássico %.0f%%",
		share(profileOnly, modern)*100, share(anyToday, modern)*100, share(classicToday, isOld)*100)
}

// "Época surpresa" leva a décadas que a pessoa pouco assiste; sem histórico, funciona igual.
func TestEraSurpriseFavorsUnwatchedDecades(t *testing.T) {
	src := newCatalog()
	var entries []Entry
	for _, m := range src.movies {
		if len(entries) < 12 && *m.Year >= 2010 && *m.Year < 2020 {
			entries = append(entries, entryFrom(m, 5, true))
		}
	}
	in2010s := func(m *services.MovieDetails) bool { return *m.Year >= 2010 && *m.Year < 2020 }
	base := runPicks(t, src, Input{Entries: entries}, 150)
	surprise := runPicks(t, src, Input{Entries: entries, Answers: Answers{Era: "surprise"}}, 150)
	if share(base, in2010s) == 0 || share(surprise, in2010s) >= share(base, in2010s)/2 {
		t.Fatalf("época surpresa deveria sair da década mais assistida: surpresa=%.2f base=%.2f", share(surprise, in2010s), share(base, in2010s))
	}
	if len(runPicks(t, src, Input{Answers: Answers{Era: "surprise"}}, 20)) != 20 {
		t.Fatal("usuário novo deveria conseguir sortear com época surpresa")
	}
	t.Logf("anos 2010: sem resposta %.0f%% x época surpresa %.0f%%", share(base, in2010s)*100, share(surprise, in2010s)*100)
}

// A explicação do clima cita só os gêneros do filme que atendem ao pedido.
func TestMoodReasonListsOnlyMatchingGenres(t *testing.T) {
	allowed := map[string]bool{}
	for _, id := range Moods["terror"].Genres {
		allowed[strings.ToLower(genreName(id))] = true
	}
	for _, r := range runPicks(t, newCatalog(), Input{Answers: Answers{Mood: "terror"}}, 60) {
		for _, reason := range r.Reasons {
			rest, ok := strings.CutPrefix(reason, "Você pediu terror e tensão, e ele é de ")
			if !ok {
				continue
			}
			for _, g := range strings.FieldsFunc(strings.TrimSuffix(rest, "."), func(c rune) bool { return c == ',' }) {
				for _, name := range strings.Split(g, " e ") {
					if name = strings.TrimSpace(name); !allowed[name] {
						t.Fatalf("citou %q, que não é de terror/tensão: %q", name, reason)
					}
				}
			}
		}
	}
}

// Responder só duração ou gêneros a evitar conta como resposta (modo "answers"), mas não
// ativa os pesos de contexto, que não teriam o que medir; o resultado é o mesmo do perfil.
func TestAnswerClassification(t *testing.T) {
	cases := []struct {
		a                    Answers
		answered, contextual bool
	}{
		{Answers{}, false, false},
		{Answers{Time: "short"}, true, false},
		{Answers{Avoid: []int{GenreHorror}}, true, false},
		{Answers{Era: "any"}, true, false},
		{Answers{Era: "surprise"}, true, true},
		{Answers{Mood: "leve"}, true, true},
		{Answers{Intensity: "heavy", Time: "long"}, true, true},
	}
	for _, c := range cases {
		if c.a.Answered() != c.answered || c.a.Contextual() != c.contextual {
			t.Errorf("%+v: answered=%v contextual=%v, esperado %v %v", c.a, c.a.Answered(), c.a.Contextual(), c.answered, c.contextual)
		}
	}

	src := newCatalog()
	timeOnly := runPicks(t, src, Input{Answers: Answers{Time: "medium"}}, 1)[0]
	if timeOnly.Mode != "answers" {
		t.Fatalf("respondeu a duração: o modo deveria ser \"answers\", veio %q", timeOnly.Mode)
	}
	if timeOnly.Scores.Context != 0 {
		t.Fatalf("duração é filtro, não pontua contexto: %+v", timeOnly.Scores)
	}
	if r := runPicks(t, src, Input{}, 1)[0]; r.Mode != "profile" {
		t.Fatalf("sem respostas, o modo deveria ser \"profile\", veio %q", r.Mode)
	}
	if r := runPicks(t, src, Input{Answers: Answers{Mood: "leve"}}, 1)[0]; r.Mode != "answers" || r.Scores.Context == 0 {
		t.Fatalf("com clima, o contexto deveria pontuar: %q %+v", r.Mode, r.Scores)
	}
}

// Se os primeiros candidatos não têm duração conhecida, a conferência de detalhes continua em
// novos lotes antes de dizer que não há filmes — sem passar do limite de consultas.
func TestDetailsCheckKeepsLookingBeforeGivingUp(t *testing.T) {
	// 30 candidatos mais bem colocados sem duração; 3 válidos (85 min) logo atrás.
	src := &fakeSource{byID: map[int]*services.MovieDetails{}}
	var cands []*candidate
	for i := 0; i < 33; i++ {
		c := cand(5000+i, 2010, []int{GenreDrama}, "D", 3000, 7.5)
		c.total = 1 - float64(i)/100
		d := c.details
		if i >= 30 {
			rt := 85
			d.Runtime = &rt
		}
		src.byID[d.ID] = d
		c.details = nil // como no sorteio: os detalhes só chegam na conferência
		cands = append(cands, c)
	}
	a := Answers{Time: "short"}
	check := func(maxChecks int) []*candidate {
		rec := New(src)
		rec.Config.MaxDetailChecks = maxChecks
		s := newScorer(nil, EraPrefs{Mode: "all"}, a)
		s.cfg = rec.Config
		fresh := make([]*candidate, len(cands))
		for i, c := range cands {
			cp := *c
			fresh[i] = &cp
		}
		return rec.checkDetails(context.Background(), s, rec.hardFilters(s, a), fresh, rec.Config.Unanswered)
	}

	// Limite antigo (3 lotes = 18 filmes): desistia mesmo havendo opções.
	if got := check(18); len(got) != 0 {
		t.Fatalf("com 18 consultas não deveria achar nada neste cenário; achou %d", len(got))
	}
	before := src.details.Load()
	got := check(DefaultConfig.MaxDetailChecks)
	if len(got) != 3 {
		t.Fatalf("deveria achar os 3 válidos depois dos 30 sem duração; achou %d", len(got))
	}
	for _, c := range got {
		if c.details.Runtime == nil || *c.details.Runtime > 90 {
			t.Fatalf("aprovou filme fora da duração: %v", c.details.Runtime)
		}
	}
	if n := src.details.Load() - before; n != 33 {
		t.Fatalf("esperava 33 consultas (6 lotes até acabar a lista), foram %d", n)
	}

	// Limite respeitado num sorteio completo sem nenhuma duração conhecida: explica e sugere.
	empty := newCatalog()
	for _, m := range empty.movies {
		m.Runtime = nil
	}
	var none *NoCandidatesError
	if _, err := New(empty).Pick(context.Background(), Input{Answers: a, Now: testNow}); !errors.As(err, &none) || !slices.Contains(none.Suggestions, "time") {
		t.Fatalf("sem nenhuma duração conhecida, deveria explicar e sugerir mudar a duração: %v", err)
	}
	if n := empty.details.Load(); n > int64(DefaultConfig.MaxDetailChecks) {
		t.Fatalf("passou do limite de consultas: %d > %d", n, DefaultConfig.MaxDetailChecks)
	} else {
		t.Logf("sem filmes válidos: parou em %d consultas (limite %d)", n, DefaultConfig.MaxDetailChecks)
	}
}
