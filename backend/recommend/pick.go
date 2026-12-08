package recommend

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"

	"hadezbox/models"
	"hadezbox/services"
)

// Source é o catálogo de filmes (o serviço do TMDB; nos testes, um catálogo falso).
type Source interface {
	Discover(ctx context.Context, p services.DiscoverParams) (*services.MoviePage, error)
	Details(ctx context.Context, id int) (*services.MovieDetails, error)
	Genres(ctx context.Context) ([]services.Genre, error)
}

// Input é tudo de que o sorteio precisa. Nada aqui é gravado.
type Input struct {
	Entries   []Entry
	Favorites []int // IDs dos favoritos do perfil
	Prefs     EraPrefs
	Answers   Answers
	Recent    []int // últimos sorteios, o mais novo primeiro
	Now       time.Time
	Rand      *rand.Rand
}

// Result é o filme sorteado com a explicação.
type Result struct {
	Movie   *services.MovieDetails `json:"movie"`
	Summary string                 `json:"summary"`
	Reasons []string               `json:"reasons"`
	// Preferências do momento que precisaram ser flexibilizadas por falta de candidatos.
	Relaxed []string `json:"relaxed"`
	Mode    string   `json:"mode"` // answers | profile | surprise
	Scores  Scores   `json:"scores"`
}

// Scores expõe as notas do filme escolhido (úteis para ajustar os pesos).
type Scores struct {
	Affinity  float64 `json:"affinity"`
	Context   float64 `json:"context"`
	Discovery float64 `json:"discovery"`
	Total     float64 `json:"total"`
}

// NoCandidatesError: as restrições explícitas não deixaram nenhum filme.
type NoCandidatesError struct {
	Constraints []string // o que estava ativo, em português
	Suggestions []string // chaves do que dá para flexibilizar: time, avoid, era_strict, era, mood, intensity
}

func (e *NoCandidatesError) Error() string {
	if len(e.Constraints) == 0 {
		return "Não encontramos nenhum filme que você ainda não tenha visto. Tente sortear de novo."
	}
	return "Não encontramos nenhum filme com " + strings.Join(e.Constraints, ", ") + ". Que tal flexibilizar algum filtro?"
}

type Recommender struct {
	Source Source
	Config Config
}

func New(source Source) *Recommender {
	return &Recommender{Source: source, Config: DefaultConfig}
}

// Pick sorteia um filme. Só lê do catálogo; não grava nada.
func (r *Recommender) Pick(ctx context.Context, in Input) (*Result, error) {
	cfg := r.Config
	if in.Now.IsZero() {
		in.Now = time.Now()
	}
	if in.Rand == nil {
		in.Rand = rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	answers := in.Answers
	if answers.Surprise {
		// "Surpreenda-me" dispensa o questionário, mas não o perfil nem os já assistidos.
		answers = Answers{Surprise: true}
	}

	genreList, err := r.Source.Genres(ctx)
	if err != nil {
		return nil, err
	}
	genreNames := make(map[int]string, len(genreList))
	for _, g := range genreList {
		genreNames[g.ID] = g.Name
	}

	entries := r.withUnloggedFavorites(ctx, in.Entries, in.Favorites)
	taste := BuildTaste(entries, in.Favorites)
	r.addPeople(ctx, taste, entries)

	s := &scorer{cfg: cfg, taste: taste, prefs: in.Prefs, answers: answers, now: in.Now, recentGenres: map[string]int{}, genreNames: genreNames}
	r.addRecentGenres(ctx, s, in.Recent)

	hard := r.hardFilters(s, answers)
	pool, err := r.gather(ctx, s, answers, hard, in.Rand)
	if err != nil {
		return nil, err
	}

	// Candidatos: válidos, não assistidos/favoritos, e dentro das restrições explícitas.
	today := in.Now.Format("2006-01-02")
	var cands []*candidate
	seen := map[int]bool{}
	for _, m := range pool {
		if seen[m.ID] || taste.Excluded[m.ID] || !valid(m, today) {
			continue
		}
		seen[m.ID] = true
		c := &candidate{MovieSummary: m, year: yearOf(m.ReleaseDate)}
		for _, id := range m.GenreIDs {
			if name, ok := genreNames[id]; ok {
				c.genres = append(c.genres, name)
			}
		}
		if hard.allows(s, c) {
			cands = append(cands, c)
		}
	}
	if len(cands) == 0 {
		return nil, hard.noCandidates(in.Prefs)
	}

	// Preferências do momento: filtram enquanto houver candidatos; senão, são flexibilizadas e avisadas.
	cands, relaxed := r.softFilters(s, cands)

	// No "Surpreenda-me", descoberta não pode virar "gêneros que a pessoa avalia mal".
	if answers.Surprise {
		if kept := filter(cands, func(c *candidate) bool {
			return taste.genreAffinity(c.genres) >= cfg.SurpriseMinGenreAffinity
		}); len(kept) > 0 {
			cands = kept
		}
	}

	// Evita repetir sorteios recentes quando houver outra opção.
	cands = avoidRecent(cands, in.Recent)

	// Modo: o que a pessoa fez. Pesos: se há respostas que o eixo de contexto consegue medir.
	// Quem só pediu duração ou gêneros a evitar respondeu ("answers"), mas essas respostas já
	// valem como filtro; dar 25% a um contexto vazio só achataria as notas.
	weights, mode := cfg.Unanswered, "profile"
	switch {
	case answers.Surprise:
		weights, mode = cfg.Surprise, "surprise"
	case answers.Contextual():
		weights, mode = cfg.Answered, "answers"
	case answers.Answered():
		mode = "answers"
	}

	for _, c := range cands {
		c.jitter = in.Rand.Float64() * cfg.Jitter
		s.scoreAffinity(c)
		s.scoreContext(c)
		s.scoreDiscovery(c)
		s.total(c, weights)
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].total > cands[j].total })

	// Confere os melhores nos detalhes (duração real, elenco, direção) e recalcula.
	finalists := r.checkDetails(ctx, s, hard, cands, weights)
	if len(finalists) == 0 {
		return nil, hard.noCandidates(in.Prefs)
	}
	chosen := weightedPick(finalists, cfg.Finalists, cfg.SelectionExponent, in.Rand)

	summary, reasons := explain(s, chosen, mode)
	return &Result{
		Movie:   chosen.details,
		Summary: summary,
		Reasons: reasons,
		Relaxed: relaxed,
		Mode:    mode,
		Scores:  Scores{Affinity: round2(chosen.affinity), Context: round2(chosen.context), Discovery: round2(chosen.discovery), Total: round2(chosen.total)},
	}, nil
}

// ---------- Restrições explícitas ----------

type hardFilters struct {
	avoid            []int
	avoidNames       []string
	runtimeMin       int
	runtimeMax       int
	timeLabel        string
	yearFrom, yearTo int // intervalo obrigatório do perfil
}

func (r *Recommender) hardFilters(s *scorer, a Answers) hardFilters {
	h := hardFilters{avoid: a.Avoid}
	if d, ok := Durations[a.Time]; ok && !a.Surprise {
		h.runtimeMin, h.runtimeMax, h.timeLabel = d.Min, d.Max, d.Label
	}
	if a.Surprise {
		h.avoid = nil
	}
	if s.prefs.Mode == "custom" && s.prefs.YearStrict {
		h.yearFrom, h.yearTo = s.prefs.YearFrom, s.prefs.YearTo
	}
	return h
}

func (h hardFilters) allows(s *scorer, c *candidate) bool {
	if intersects(c.GenreIDs, h.avoid) {
		return false
	}
	if (h.yearFrom > 0 || h.yearTo > 0) && !s.inCustomRange(c) {
		return false
	}
	return true
}

// allowsDetails confere o que só os detalhes dizem: a duração real e os gêneros completos.
func (h hardFilters) allowsDetails(d *services.MovieDetails) bool {
	if intersects(d.GenreIDs, h.avoid) {
		return false
	}
	if h.runtimeMin > 0 || h.runtimeMax > 0 {
		if d.Runtime == nil { // duração desconhecida: não dá para garantir o que foi pedido
			return false
		}
		if (h.runtimeMin > 0 && *d.Runtime < h.runtimeMin) || (h.runtimeMax > 0 && *d.Runtime > h.runtimeMax) {
			return false
		}
	}
	return true
}

func (h hardFilters) noCandidates(prefs EraPrefs) error {
	e := &NoCandidatesError{}
	if h.timeLabel != "" {
		e.Constraints = append(e.Constraints, "duração de "+h.timeLabel)
		e.Suggestions = append(e.Suggestions, "time")
	}
	if len(h.avoid) > 0 {
		e.Constraints = append(e.Constraints, fmt.Sprintf("%d gêneros evitados", len(h.avoid)))
		e.Suggestions = append(e.Suggestions, "avoid")
	}
	if h.yearFrom > 0 || h.yearTo > 0 {
		e.Constraints = append(e.Constraints, fmt.Sprintf("o intervalo obrigatório de anos do seu perfil (%s)", yearRange(prefs)))
		e.Suggestions = append(e.Suggestions, "era_strict")
	}
	return e
}

// ---------- Preferências do momento ----------

func (r *Recommender) softFilters(s *scorer, cands []*candidate) ([]*candidate, []string) {
	a := s.answers
	type soft struct {
		key, label string
		keep       func(*candidate) bool
	}
	var softs []soft
	if m, ok := Moods[a.Mood]; ok && len(m.Genres) > 0 {
		softs = append(softs, soft{"mood", "clima: " + m.Label, func(c *candidate) bool { return intersects(c.GenreIDs, m.Genres) }})
	}
	switch a.Era {
	case "modern":
		softs = append(softs, soft{"era", "época: filmes mais modernos", s.isModern})
	case "classic":
		// Pede um clássico de verdade: antigo E reconhecido. Se não houver, aceita só antigo.
		softs = append(softs, soft{"era", "época: clássico", func(c *candidate) bool {
			return s.isAcclaimedClassic(c) || (s.isOld(c) && c.VoteCount >= 300 && c.VoteAverage >= 7)
		}})
	}
	if a.Intensity != "" {
		want := a.Intensity
		softs = append(softs, soft{"intensity", "intensidade: " + intensityLabels[want], func(c *candidate) bool { return intensityOf(c.GenreIDs) == want }})
	}
	if a.Discover == "obscure" {
		max := s.cfg.ObscureMaxVotes
		softs = append(softs, soft{"discover", "obra pouco conhecida", func(c *candidate) bool { return c.VoteCount < max }})
	}
	if a.Discover == "foreign" {
		main := s.taste.mainLanguages()
		softs = append(softs, soft{"discover", "outro país ou cultura", func(c *candidate) bool { return !main[c.OriginalLanguage] }})
	}

	// Tenta com todas; se não sobrar nada, solta a última, depois a penúltima… e avisa.
	relaxed := []string{}
	for n := len(softs); n >= 0; n-- {
		kept := cands
		for _, f := range softs[:n] {
			kept = filter(kept, f.keep)
		}
		if len(kept) > 0 {
			for _, f := range softs[n:] {
				relaxed = append(relaxed, f.label)
			}
			return kept, relaxed
		}
	}
	return cands, relaxed
}

// ---------- Catálogo ----------

// gather busca algumas páginas do TMDB em paralelo, cada uma com um "ângulo" diferente,
// todas já com as restrições explícitas aplicadas no próprio TMDB.
func (r *Recommender) gather(ctx context.Context, s *scorer, a Answers, h hardFilters, rng *rand.Rand) ([]services.MovieSummary, error) {
	base := services.DiscoverParams{
		WithoutGenres: append([]int{GenreTVMovie}, h.avoid...),
		ReleasedTo:    s.now.Format("2006-01-02"),
		RuntimeMin:    h.runtimeMin,
		RuntimeMax:    h.runtimeMax,
	}
	if h.yearFrom > 0 {
		base.ReleasedFrom = fmt.Sprintf("%04d-01-01", h.yearFrom)
	}
	if h.yearTo > 0 && fmt.Sprintf("%04d-12-31", h.yearTo) < base.ReleasedTo {
		base.ReleasedTo = fmt.Sprintf("%04d-12-31", h.yearTo)
	}
	modernFrom := fmt.Sprintf("%04d-01-01", s.now.Year()-s.cfg.ModernYears)
	classicTo := fmt.Sprintf("%04d-12-31", s.now.Year()-s.cfg.ClassicMinAge)

	with := func(mod func(p *services.DiscoverParams)) services.DiscoverParams {
		p := base
		p.WithoutGenres = slices.Clone(base.WithoutGenres)
		mod(&p)
		return p
	}
	type source struct {
		params  services.DiscoverParams
		maxPage int
	}
	sources := []source{
		{with(func(p *services.DiscoverParams) { p.SortBy, p.VoteCountMin = "vote_average.desc", 1000 }), 20},
		{with(func(p *services.DiscoverParams) { p.SortBy, p.VoteCountMin = "popularity.desc", 300 }), 15},
	}
	if fav := genreIDsFor(s.taste.favoriteGenres(3)); len(fav) > 0 {
		sources = append(sources, source{with(func(p *services.DiscoverParams) {
			p.SortBy, p.VoteCountMin, p.WithGenres = "vote_average.desc", 300, fav
		}), 8})
	}
	if m, ok := Moods[a.Mood]; ok && len(m.Genres) > 0 {
		sources = append(sources, source{with(func(p *services.DiscoverParams) {
			p.SortBy, p.VoteCountMin, p.WithGenres = "vote_average.desc", 200, m.Genres
		}), 10})
	}
	// Fontes de época: pela resposta de hoje ou, sem ela, pela preferência do perfil.
	// Só entram se o intervalo obrigatório (se houver) ainda permitir aquela época.
	wantClassic := a.Era == "classic" || (a.Era == "" && (s.prefs.Mode == "classics" || s.prefs.Mode == "modern_open"))
	wantModern := a.Era == "modern" || (a.Era == "" && (s.prefs.Mode == "modern" || s.prefs.Mode == "modern_open"))
	classicPossible := h.yearFrom == 0 || h.yearFrom <= s.now.Year()-s.cfg.ClassicMinAge
	modernPossible := h.yearTo == 0 || h.yearTo >= s.now.Year()-s.cfg.ModernYears
	if wantClassic && classicPossible {
		sources = append(sources, source{with(func(p *services.DiscoverParams) {
			p.SortBy, p.VoteCountMin = "vote_average.desc", 500
			if p.ReleasedTo > classicTo {
				p.ReleasedTo = classicTo
			}
		}), 10})
	}
	if wantModern && modernPossible {
		sources = append(sources, source{with(func(p *services.DiscoverParams) {
			p.SortBy, p.VoteCountMin = "vote_average.desc", 400
			if p.ReleasedFrom < modernFrom {
				p.ReleasedFrom = modernFrom
			}
		}), 10})
	}
	if a.Era == "surprise" {
		// Uma década sorteada, de preferência entre as que a pessoa menos assiste.
		from, to := s.surpriseDecade(rng)
		if (h.yearTo == 0 || from <= h.yearTo) && (h.yearFrom == 0 || to >= h.yearFrom) {
			sources = append(sources, source{with(func(p *services.DiscoverParams) {
				p.SortBy, p.VoteCountMin = "vote_average.desc", 200
				if f := fmt.Sprintf("%04d-01-01", from); f > p.ReleasedFrom {
					p.ReleasedFrom = f
				}
				if t := fmt.Sprintf("%04d-12-31", to); t < p.ReleasedTo {
					p.ReleasedTo = t
				}
			}), 5})
		}
	}
	if a.Discover == "obscure" || a.Surprise {
		sources = append(sources, source{with(func(p *services.DiscoverParams) {
			p.SortBy, p.VoteCountMin, p.VoteCountMax, p.VoteAvgMin = "vote_average.desc", 40, s.cfg.ObscureMaxVotes, 6.8
		}), 10})
	}
	if a.Discover == "foreign" || a.Mood == "diferente" || a.Discover == "outside" || a.Surprise {
		main := s.taste.mainLanguages()
		options := []string{}
		for _, l := range foreignLanguages {
			if !main[l] {
				options = append(options, l)
			}
		}
		if len(options) > 0 {
			lang := options[rng.IntN(len(options))]
			sources = append(sources, source{with(func(p *services.DiscoverParams) {
				p.SortBy, p.VoteCountMin, p.WithLanguage = "vote_average.desc", 100, lang
			}), 5})
		}
	}

	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		pool    []services.MovieSummary
		lastErr error
	)
	for _, src := range sources {
		p := src.params
		p.Page = 1 + rng.IntN(src.maxPage)
		wg.Add(1)
		go func() {
			defer wg.Done()
			page, err := r.Source.Discover(ctx, p)
			if err == nil && len(page.Results) == 0 && p.Page > 1 {
				// A página sorteada passou do fim da lista: usa a primeira.
				p.Page = 1
				page, err = r.Source.Discover(ctx, p)
			}
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				lastErr = err
				return
			}
			pool = append(pool, page.Results...)
		}()
	}
	wg.Wait()
	if len(pool) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return pool, nil
}

// withUnloggedFavorites: um favorito do perfil que não está no diário também revela gosto.
// Busca gêneros, direção e ano dele no TMDB e o trata, só em memória, como filme favoritado
// (sem nota nem curtida: nada é inventado nem gravado).
func (r *Recommender) withUnloggedFavorites(ctx context.Context, entries []Entry, favorites []int) []Entry {
	logged := map[int]bool{}
	for _, e := range entries {
		logged[e.TmdbID] = true
	}
	var missing []int
	for _, id := range favorites {
		if !logged[id] {
			missing = append(missing, id)
		}
	}
	if len(missing) == 0 {
		return entries
	}
	found := make([]*services.MovieDetails, len(missing))
	var wg sync.WaitGroup
	for i, id := range missing {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if d, err := r.Source.Details(ctx, id); err == nil {
				found[i] = d
			}
		}()
	}
	wg.Wait()
	out := slices.Clone(entries)
	for _, d := range found {
		if d == nil {
			continue
		}
		e := Entry{TmdbID: d.ID, Title: d.Title, Genres: d.Genres, Director: strings.Join(d.Directors, ", "), Favorite: true}
		if e.Director == "" {
			e.Director = d.Director
		}
		if d.Year != nil {
			e.Year = *d.Year
		}
		out = append(out, e)
	}
	return out
}

// addPeople busca elenco e idioma dos filmes que mais revelam gosto (com cache no serviço).
func (r *Recommender) addPeople(ctx context.Context, t *Taste, entries []Entry) {
	films := TasteFilms(entries, 10)
	if len(films) == 0 {
		return
	}
	total := 0.0
	for _, f := range films {
		total += f.weight()
	}
	type res struct {
		e Entry
		d *services.MovieDetails
	}
	out := make([]res, len(films))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, f := range films {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if d, err := r.Source.Details(ctx, f.TmdbID); err == nil {
				out[i] = res{f, d}
			}
		}()
	}
	wg.Wait()
	for _, o := range out {
		if o.d != nil {
			t.AddFilmDetails(o.e, o.d.Cast, o.d.OriginalLanguage, total)
		}
	}
	// Só vale como gosto um ator que aparece em mais de um filme (ou num favorito).
	for name, p := range t.Actors {
		if len(p.Titles) < 2 && p.Score < 2.5 {
			delete(t.Actors, name)
		}
	}
}

func (r *Recommender) addRecentGenres(ctx context.Context, s *scorer, recent []int) {
	for i, id := range recent {
		if i >= s.cfg.RecentForVariety {
			break
		}
		if d, err := r.Source.Details(ctx, id); err == nil {
			for _, g := range d.Genres {
				s.recentGenres[g]++
			}
		}
	}
}

// checkDetails confere os melhores colocados nos detalhes e devolve os aprovados, reordenados.
// Segue em lotes até ter finalistas suficientes, acabar a lista ou atingir MaxDetailChecks,
// para não concluir "nenhum filme" só porque os primeiros não tinham duração ou detalhes.
func (r *Recommender) checkDetails(ctx context.Context, s *scorer, h hardFilters, cands []*candidate, w Weights) []*candidate {
	var approved []*candidate
	for start := 0; start < len(cands) && start < s.cfg.MaxDetailChecks && len(approved) < s.cfg.Finalists; start += s.cfg.Shortlist {
		if ctx.Err() != nil { // a requisição foi cancelada: não adianta seguir consultando
			break
		}
		end := min(start+s.cfg.Shortlist, len(cands), s.cfg.MaxDetailChecks)
		batch := cands[start:end]
		var wg sync.WaitGroup
		for _, c := range batch {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if d, err := r.Source.Details(ctx, c.ID); err == nil {
					c.details = d
				}
			}()
		}
		wg.Wait()
		for _, c := range batch {
			if c.details == nil || !h.allowsDetails(c.details) {
				continue
			}
			if len(c.details.Genres) > 0 {
				c.genres = c.details.Genres
				c.GenreIDs = c.details.GenreIDs
			}
			s.scoreAffinity(c)
			s.scoreContext(c)
			s.scoreDiscovery(c)
			s.total(c, w)
			approved = append(approved, c)
		}
	}
	sort.SliceStable(approved, func(i, j int) bool { return approved[i].total > approved[j].total })
	return approved
}

// weightedPick sorteia entre os n primeiros com probabilidade proporcional a nota^exp.
func weightedPick(cands []*candidate, n int, exp float64, rng *rand.Rand) *candidate {
	if len(cands) < n {
		n = len(cands)
	}
	top := cands[:n]
	sum := 0.0
	weights := make([]float64, n)
	for i, c := range top {
		weights[i] = math.Pow(math.Max(c.total, 0.01), exp)
		sum += weights[i]
	}
	x := rng.Float64() * sum
	for i, w := range weights {
		if x < w {
			return top[i]
		}
		x -= w
	}
	return top[n-1]
}

// avoidRecent: tira os sorteios recentes; se só restarem recentes, tira ao menos o último.
func avoidRecent(cands []*candidate, recent []int) []*candidate {
	if len(recent) == 0 {
		return cands
	}
	if fresh := filter(cands, func(c *candidate) bool { return !slices.Contains(recent, c.ID) }); len(fresh) > 0 {
		return fresh
	}
	if notLast := filter(cands, func(c *candidate) bool { return c.ID != recent[0] }); len(notLast) > 0 {
		return notLast
	}
	return cands
}

func filter(cands []*candidate, keep func(*candidate) bool) []*candidate {
	out := make([]*candidate, 0, len(cands))
	for _, c := range cands {
		if keep(c) {
			out = append(out, c)
		}
	}
	return out
}

func valid(m services.MovieSummary, today string) bool {
	return m.ID > 0 && strings.TrimSpace(m.Title) != "" && m.PosterPath != "" && m.ReleaseDate != "" && m.ReleaseDate <= today
}

func yearOf(date string) int {
	if y := models.YearFromDate(date); y != nil {
		return *y
	}
	return 0
}

// genreIDsFor traduz nomes de gênero do diário para IDs do TMDB.
func genreIDsFor(names []string) []int {
	ids := []int{}
	for _, n := range names {
		if id, ok := genreIDByName[strings.ToLower(n)]; ok {
			ids = append(ids, id)
		}
	}
	return ids
}

var genreIDByName = map[string]int{
	"ação": GenreAction, "aventura": GenreAdventure, "animação": GenreAnimation, "comédia": GenreComedy,
	"crime": GenreCrime, "documentário": GenreDocumentary, "drama": GenreDrama, "família": GenreFamily,
	"fantasia": GenreFantasy, "história": GenreHistory, "terror": GenreHorror, "música": GenreMusic,
	"mistério": GenreMystery, "romance": GenreRomance, "ficção científica": GenreSciFi,
	"cinema tv": GenreTVMovie, "thriller": GenreThriller, "guerra": GenreWar, "faroeste": GenreWestern,
}

func yearRange(p EraPrefs) string {
	switch {
	case p.YearFrom > 0 && p.YearTo > 0:
		return fmt.Sprintf("%d a %d", p.YearFrom, p.YearTo)
	case p.YearFrom > 0:
		return fmt.Sprintf("a partir de %d", p.YearFrom)
	default:
		return fmt.Sprintf("até %d", p.YearTo)
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }
