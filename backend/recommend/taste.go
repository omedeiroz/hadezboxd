package recommend

import (
	"math"
	"sort"
	"strings"
)

// Entry é um filme do diário, com o que a pessoa registrou sobre ele.
type Entry struct {
	TmdbID    int
	Title     string
	Genres    []string // nomes em português, como guardados no diário
	Director  string   // um ou mais nomes separados por vírgula
	Year      int      // 0 = desconhecido
	Rating    float64  // 0 = sem nota
	Liked     bool
	Favorite  bool // está entre os favoritos do perfil
	HasReview bool
}

// weight diz o quanto um filme revela gosto (positivo) ou desgosto (negativo).
// Assistir sem nota nem curtida revela pouco; curtida, favorito e nota alta revelam muito;
// nota baixa (abaixo de 3) puxa para baixo.
func (e Entry) weight() float64 {
	w := 0.3
	if e.Liked {
		w += 1
	}
	if e.Favorite {
		w += 1.5
	}
	if e.Rating > 0 {
		w += (e.Rating - 3) * 0.8
	}
	if e.HasReview {
		w += 0.2
	}
	return w
}

// loved: o que conta como "você gostou" nas explicações.
func (e Entry) loved() bool { return e.Liked || e.Favorite || e.Rating >= 4 }

// personStat junta quanto alguém aparece no que a pessoa gostou e em quais filmes.
type personStat struct {
	Score  float64
	Titles []string
}

type genreStat struct {
	Films   int     // quantos filmes do diário têm o gênero
	Loved   int     // quantos desses a pessoa curtiu, favoritou ou deu 4+
	Score   float64 // soma dos pesos
	Rated   int
	RateSum float64
}

// Taste é o gosto demonstrado. Nada aqui é presumido: tudo vem do diário e do perfil.
type Taste struct {
	Films         int
	Signals       int // filmes com curtida, favorito, nota ou resenha
	Genres        map[string]*genreStat
	maxGenre      float64 // maior soma positiva
	minGenre      float64 // maior soma negativa, em módulo (com piso)
	Directors     map[string]*personStat
	Actors        map[string]*personStat
	DecadeShare   map[int]float64 // fração do "gosto positivo" em cada década
	maxDecade     float64
	LanguageShare map[string]float64
	Excluded      map[int]bool // assistidos e favoritos
}

// BuildTaste calcula o gosto a partir do diário e dos IDs dos favoritos do perfil.
func BuildTaste(entries []Entry, favoriteIDs []int) *Taste {
	t := &Taste{
		Genres:        map[string]*genreStat{},
		Directors:     map[string]*personStat{},
		Actors:        map[string]*personStat{},
		DecadeShare:   map[int]float64{},
		LanguageShare: map[string]float64{},
		Excluded:      map[int]bool{},
	}
	for _, id := range favoriteIDs {
		t.Excluded[id] = true
	}

	positive := 0.0
	for _, e := range entries {
		t.Excluded[e.TmdbID] = true
		t.Films++
		if e.Liked || e.Favorite || e.Rating > 0 || e.HasReview {
			t.Signals++
		}
		w := e.weight()
		for _, g := range e.Genres {
			s := t.Genres[g]
			if s == nil {
				s = &genreStat{}
				t.Genres[g] = s
			}
			s.Films++
			s.Score += w
			if e.loved() {
				s.Loved++
			}
			if e.Rating > 0 {
				s.Rated++
				s.RateSum += e.Rating
			}
		}
		if w > 0 {
			for _, d := range splitNames(e.Director) {
				addPerson(t.Directors, d, w, e.Title)
			}
			if e.Year > 0 {
				t.DecadeShare[decade(e.Year)] += w
				positive += w
			}
		}
	}
	for _, s := range t.Genres {
		if s.Score > 0 {
			t.maxGenre = math.Max(t.maxGenre, s.Score)
		} else {
			t.minGenre = math.Max(t.minGenre, -s.Score)
		}
	}
	// Positivos e negativos têm escalas próprias: um gênero que a pessoa avalia mal não fica
	// "quase neutro" só porque outro gênero tem muitos filmes curtidos. O piso de 25% evita
	// que um único deslize pequeno vire "detesta".
	t.minGenre = math.Max(t.minGenre, t.maxGenre*0.25)
	if positive > 0 {
		for d := range t.DecadeShare {
			t.DecadeShare[d] /= positive
			t.maxDecade = math.Max(t.maxDecade, t.DecadeShare[d])
		}
	}
	return t
}

// TasteFilms devolve os filmes que mais revelam gosto (para buscar elenco e idioma).
func TasteFilms(entries []Entry, limit int) []Entry {
	picked := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.weight() >= 1.3 {
			picked = append(picked, e)
		}
	}
	sort.SliceStable(picked, func(i, j int) bool { return picked[i].weight() > picked[j].weight() })
	if len(picked) > limit {
		picked = picked[:limit]
	}
	return picked
}

// AddFilmDetails acrescenta elenco e idioma de um filme de que a pessoa gostou.
func (t *Taste) AddFilmDetails(e Entry, cast []string, language string, totalWeight float64) {
	w := e.weight()
	for i, name := range cast {
		if i >= 6 { // só os primeiros nomes do elenco
			break
		}
		addPerson(t.Actors, name, w, e.Title)
	}
	if language != "" && totalWeight > 0 {
		t.LanguageShare[language] += w / totalWeight
	}
}

// genreAffinity vai de 0 (gêneros que a pessoa avalia mal) a 1 (os que mais curte); 0,5 = neutro.
func (t *Taste) genreAffinity(genres []string) float64 {
	if (t.maxGenre == 0 && t.minGenre == 0) || len(genres) == 0 {
		return 0.5
	}
	best, sum, known := -1.0, 0.0, 0
	for _, g := range genres {
		if s := t.Genres[g]; s != nil {
			v := 0.0
			if s.Score > 0 && t.maxGenre > 0 {
				v = s.Score / t.maxGenre
			} else if s.Score < 0 && t.minGenre > 0 {
				v = s.Score / t.minGenre
			}
			sum += v
			known++
			best = math.Max(best, v)
		}
	}
	if known == 0 {
		return 0.5
	}
	// Metade pelo melhor gênero em comum, metade pela média: um filme de suspense com
	// romance não é penalizado demais por um romance que a pessoa nunca avaliou.
	return clamp01((0.5*best+0.5*sum/float64(len(genres)))/2 + 0.5)
}

// familiarity: fração dos filmes do diário que dividem algum gênero com o candidato.
func (t *Taste) familiarity(genres []string) float64 {
	if t.Films == 0 || len(genres) == 0 {
		return 0
	}
	most := 0
	for _, g := range genres {
		if s := t.Genres[g]; s != nil && s.Films > most {
			most = s.Films
		}
	}
	return float64(most) / float64(t.Films)
}

func (t *Taste) decadeAffinity(year int) float64 {
	if t.maxDecade == 0 || year == 0 {
		return 0.5
	}
	return t.DecadeShare[decade(year)] / t.maxDecade
}

func (t *Taste) languageAffinity(lang string) float64 {
	if len(t.LanguageShare) == 0 {
		return 0.5
	}
	maxShare := 0.0
	for _, v := range t.LanguageShare {
		maxShare = math.Max(maxShare, v)
	}
	return t.LanguageShare[lang] / maxShare
}

// mainLanguages: idiomas que somam ao menos 15% do gosto (para "outro país ou cultura").
func (t *Taste) mainLanguages() map[string]bool {
	out := map[string]bool{}
	for lang, share := range t.LanguageShare {
		if share >= 0.15 {
			out[lang] = true
		}
	}
	if len(out) == 0 {
		// Sem histórico de idiomas, "outro país" = fora do inglês, que domina o catálogo do TMDB.
		out["en"] = true
	}
	return out
}

// favoriteGenres: gêneros com afinidade claramente positiva, do mais forte ao mais fraco.
func (t *Taste) favoriteGenres(limit int) []string {
	type kv struct {
		name  string
		score float64
	}
	list := []kv{}
	for name, s := range t.Genres {
		if s.Loved >= 2 && s.Score > 0 {
			list = append(list, kv{name, s.Score})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].score > list[j].score })
	out := []string{}
	for i, item := range list {
		if i >= limit {
			break
		}
		out = append(out, item.name)
	}
	return out
}

func addPerson(m map[string]*personStat, name string, w float64, title string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}
	p := m[name]
	if p == nil {
		p = &personStat{}
		m[name] = p
	}
	p.Score += w
	if title != "" && len(p.Titles) < 3 {
		p.Titles = append(p.Titles, title)
	}
}

func splitNames(s string) []string {
	out := []string{}
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func decade(year int) int { return year / 10 * 10 }

func clamp01(v float64) float64 { return math.Max(0, math.Min(1, v)) }
