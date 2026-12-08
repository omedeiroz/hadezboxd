package recommend

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"time"

	"hadezbox/services"
)

// Answers são as respostas do questionário de hoje. Valem só para este sorteio.
type Answers struct {
	Mood      string // chave de Moods ou ""
	Time      string // chave de Durations ou ""
	Discover  string // similar | acclaimed | obscure | foreign | outside | ""
	Intensity string // light | moderate | heavy | ""
	Era       string // modern | any | classic | surprise | ""
	Avoid     []int  // IDs de gêneros a evitar
	Surprise  bool   // modo "Surpreenda-me": ignora as outras respostas
}

// As respostas têm dois papéis diferentes, verificados separadamente:
//   - Contextual: perguntas que pontuam o filme (clima, descoberta, intensidade, época
//     moderna/clássica/surpresa). Só com elas o eixo de contexto tem o que medir, então só
//     elas ativam os pesos "Answered".
//   - Answered: qualquer resposta, inclusive as que são só restrições (duração, gêneros a
//     evitar) ou só neutralizam a época do perfil ("qualquer época"). Decide o modo informado.

// Contextual diz se alguma pergunta que pontua o filme foi respondida.
func (a Answers) Contextual() bool {
	return a.Mood != "" || a.Discover != "" || a.Intensity != "" || (a.Era != "" && a.Era != "any")
}

// Answered diz se a pessoa respondeu qualquer pergunta.
func (a Answers) Answered() bool {
	return a.Contextual() || a.Era != "" || a.Time != "" || len(a.Avoid) > 0
}

// EraPrefs é a preferência permanente de época do perfil.
type EraPrefs struct {
	Mode       string // modern | modern_open | all | classics | custom
	YearFrom   int    // 0 = sem limite
	YearTo     int
	YearStrict bool // intervalo obrigatório (só no modo custom)
}

// candidate é um filme da lista do TMDB, com o que já sabemos dele.
type candidate struct {
	services.MovieSummary
	genres  []string // nomes em português
	year    int
	details *services.MovieDetails

	affinity, context, discovery, total float64
	jitter                              float64 // variação aleatória pequena (Config.Jitter)
	// Evidências usadas na nota, para a explicação.
	tasteReasons, contextReasons, discoveryReasons []reason
}

// reason é uma evidência com força (para escolher as mais relevantes) e duas formas de texto:
// uma oração que cabe depois de "porque" e uma frase completa para a lista.
type reason struct {
	strength float64
	clause   string
	detail   string
}

type scorer struct {
	cfg          Config
	taste        *Taste
	prefs        EraPrefs
	answers      Answers
	now          time.Time
	recentGenres map[string]int // gêneros dos últimos sorteios
	genreNames   map[int]string // ID do TMDB -> nome em português
}

func (s *scorer) age(c *candidate) int {
	if c.year == 0 {
		return 0
	}
	return s.now.Year() - c.year
}

func (s *scorer) isModern(c *candidate) bool { return c.year > 0 && s.age(c) <= s.cfg.ModernYears }
func (s *scorer) isOld(c *candidate) bool    { return c.year > 0 && s.age(c) >= s.cfg.ClassicMinAge }

// isAcclaimedClassic separa "antigo" de "clássico reconhecido": idade E muitos votos E nota alta.
func (s *scorer) isAcclaimedClassic(c *candidate) bool {
	return s.isOld(c) && c.VoteCount >= s.cfg.AcclaimedMinVotes && c.VoteAverage >= s.cfg.AcclaimedMinRating
}

func (s *scorer) isAcclaimed(c *candidate) bool {
	return c.VoteCount >= s.cfg.AcclaimedMinVotes && c.VoteAverage >= 7.8
}

// quality: nota no TMDB puxada para 6,5 quando há poucos votos (média bayesiana), em 0..1.
func quality(c *candidate) float64 {
	const prior, priorVotes = 6.5, 300.0
	n := float64(c.VoteCount)
	q := (c.VoteAverage*n + prior*priorVotes) / (n + priorVotes)
	return clamp01((q - 5) / 3.5)
}

func intensityOf(ids []int) string {
	has := func(list []int) bool {
		for _, id := range ids {
			if slices.Contains(list, id) {
				return true
			}
		}
		return false
	}
	switch {
	case has(heavyGenres):
		return "heavy"
	case has(lightGenres) && !slices.Contains(ids, GenreDrama):
		return "light"
	default:
		return "moderate"
	}
}

var intensityLabels = map[string]string{"light": "leve", "moderate": "de intensidade moderada", "heavy": "pesado e intenso"}

// eraScore aplica a preferência permanente de época (0..1). "Todas as épocas" é neutro (0,5)
// para qualquer ano, de propósito: nenhuma década é privilegiada.
//
// Se a pessoa respondeu a pergunta de época hoje (moderno, clássico, qualquer época ou
// surpresa), essa resposta substitui a preferência do perfil neste sorteio: a época passa a
// contar só no contexto, e aqui fica neutra. O intervalo obrigatório continua sendo filtro.
func (s *scorer) eraScore(c *candidate) float64 {
	if s.answers.Era != "" && !s.answers.Surprise {
		return 0.5
	}
	switch s.prefs.Mode {
	case "modern":
		switch {
		case s.isModern(c):
			return 1
		// Prioriza sem excluir: a diferença para um antigo (no máximo 0,5 × peso de época)
		// fica ao alcance de um filme antigo bem mais compatível com o gosto.
		case s.isAcclaimedClassic(c):
			return 0.6
		case s.isOld(c):
			return 0.5
		default:
			return 0.75
		}
	case "modern_open":
		switch {
		case s.isModern(c):
			return 1
		case s.isAcclaimedClassic(c):
			return 0.8
		case s.isOld(c):
			return 0.45
		default:
			return 0.7
		}
	case "classics":
		switch {
		case s.isAcclaimedClassic(c):
			return 1
		case s.isOld(c):
			return 0.75
		case s.isModern(c):
			return 0.5
		default:
			return 0.6
		}
	case "custom":
		if s.inCustomRange(c) {
			return 1
		}
		return 0.25
	default:
		return 0.5
	}
}

// surpriseDecade sorteia uma década (de 1930 até a atual) para a "época surpresa", com mais
// chance para as que menos aparecem no gosto da pessoa. Sem histórico, todas têm a mesma chance.
func (s *scorer) surpriseDecade(rng *rand.Rand) (from, to int) {
	var decades []int
	var weights []float64
	sum := 0.0
	for d := 1930; d <= decade(s.now.Year()); d += 10 {
		w := 1.0
		if s.taste.maxDecade > 0 {
			w = 0.15 + (1 - s.taste.DecadeShare[d]/s.taste.maxDecade)
		}
		decades = append(decades, d)
		weights = append(weights, w)
		sum += w
	}
	x := rng.Float64() * sum
	for i, w := range weights {
		if x < w {
			return decades[i], decades[i] + 9
		}
		x -= w
	}
	last := decades[len(decades)-1]
	return last, last + 9
}

func (s *scorer) inCustomRange(c *candidate) bool {
	if c.year == 0 {
		return false
	}
	return (s.prefs.YearFrom == 0 || c.year >= s.prefs.YearFrom) && (s.prefs.YearTo == 0 || c.year <= s.prefs.YearTo)
}

// scoreAffinity: o gosto demonstrado. Diretores e atores só entram depois dos detalhes.
func (s *scorer) scoreAffinity(c *candidate) {
	w := s.cfg.Affinity
	t := s.taste
	c.tasteReasons = nil

	genre := t.genreAffinity(c.genres)
	people := 0.5
	decadeAff := t.decadeAffinity(c.year)
	lang := t.languageAffinity(c.OriginalLanguage)
	era := s.eraScore(c)
	q := quality(c)

	// Gêneros: cita o gênero em comum mais curtido (só com ao menos 2 filmes curtidos nele).
	bestGenre, bestLoved := "", 0
	for _, g := range c.genres {
		if st := t.Genres[g]; st != nil && st.Loved > bestLoved && st.Score > 0 {
			bestGenre, bestLoved = g, st.Loved
		}
	}
	if bestLoved >= 2 {
		c.tasteReasons = append(c.tasteReasons, reason{
			strength: genre,
			clause:   fmt.Sprintf("você curtiu ou avaliou bem %d filmes de %s", bestLoved, strings.ToLower(bestGenre)),
			detail:   fmt.Sprintf("%s: %d filmes do seu diário que você curtiu, favoritou ou avaliou com 4 estrelas ou mais.", bestGenre, bestLoved),
		})
	}

	if c.details != nil {
		people = 0
		for _, d := range c.details.Directors {
			if p := t.Directors[d]; p != nil && p.Score > 0 {
				people += p.Score / 3
				c.tasteReasons = append(c.tasteReasons, reason{
					strength: 0.9,
					clause:   fmt.Sprintf("é dirigido por %s, de %s", d, joinTitles(p.Titles)),
					detail:   fmt.Sprintf("Direção de %s, o mesmo de %s.", d, joinTitles(p.Titles)),
				})
			}
		}
		for i, actor := range c.details.Cast {
			if i >= 8 {
				break
			}
			if p := t.Actors[actor]; p != nil && p.Score > 0 {
				people += p.Score / 5
				if len(p.Titles) > 0 {
					c.tasteReasons = append(c.tasteReasons, reason{
						strength: 0.7,
						clause:   fmt.Sprintf("tem %s, de %s", actor, joinTitles(p.Titles)),
						detail:   fmt.Sprintf("Com %s, que está em %s.", actor, joinTitles(p.Titles)),
					})
				}
			}
		}
		people = clamp01(0.5 + people/2)
	}

	if s.prefs.Mode != "" && s.prefs.Mode != "all" && era >= 0.8 {
		label := map[string]string{
			"modern":      "sua preferência por filmes modernos",
			"modern_open": "sua preferência por filmes modernos, aberta a clássicos",
			"classics":    "sua preferência por clássicos",
			"custom":      "o intervalo de anos que você prefere",
		}[s.prefs.Mode]
		c.tasteReasons = append(c.tasteReasons, reason{
			strength: 0.5,
			clause:   "combina com " + label,
			detail:   fmt.Sprintf("Lançado em %d, dentro da %s (perfil).", c.year, strings.TrimPrefix(label, "sua ")),
		})
	}

	// Com poucos sinais de gosto, gêneros/pessoas/décadas/idiomas ficam neutros (0,5) sozinhos.
	c.affinity = (w.Genre*genre + w.People*people + w.Decade*decadeAff + w.Language*lang + w.Quality*q + w.Era*era) /
		(w.Genre + w.People + w.Decade + w.Language + w.Quality + w.Era)
}

// scoreContext: o quanto atende às respostas de hoje (só as perguntas respondidas contam).
func (s *scorer) scoreContext(c *candidate) {
	a := s.answers
	c.contextReasons = nil
	parts, sum := 0, 0.0
	add := func(v float64) { parts++; sum += v }

	if a.Surprise {
		c.context = 0
		return
	}
	if m, ok := Moods[a.Mood]; ok {
		if a.Mood == "diferente" {
			v := 1 - s.taste.familiarity(c.genres)
			add(v)
			if v >= 0.6 && s.taste.Films > 0 {
				c.contextReasons = append(c.contextReasons, reason{0.8, "você pediu algo diferente e ele foge dos gêneros que você mais assiste",
					"Você pediu algo diferente: os gêneros dele aparecem pouco no seu diário."})
			}
		} else {
			hit := intersects(c.GenreIDs, m.Genres)
			add(boolScore(hit))
			if hit {
				// Cita só os gêneros do filme que atendem ao pedido.
				matched := []string{}
				for _, id := range c.GenreIDs {
					if name := s.genreNames[id]; name != "" && slices.Contains(m.Genres, id) {
						matched = append(matched, strings.ToLower(name))
					}
				}
				detail := fmt.Sprintf("Você pediu %s.", m.Label)
				if len(matched) > 0 {
					detail = fmt.Sprintf("Você pediu %s, e ele é de %s.", m.Label, joinTitles(matched))
				}
				c.contextReasons = append(c.contextReasons, reason{1, "você pediu " + m.Label, detail})
			}
		}
	}
	if a.Intensity != "" {
		got := intensityOf(c.GenreIDs)
		v := 0.0
		switch {
		case got == a.Intensity:
			v = 1
		case got == "moderate" || a.Intensity == "moderate":
			v = 0.4
		}
		add(v)
		if v == 1 {
			c.contextReasons = append(c.contextReasons, reason{0.6, "você queria algo " + intensityLabels[a.Intensity],
				fmt.Sprintf("Intensidade: você pediu algo %s (estimado pelos gêneros).", intensityLabels[a.Intensity])})
		}
	}
	switch a.Era {
	case "modern":
		v := 0.0
		if s.isModern(c) {
			v = 1
		} else if s.age(c) <= 30 {
			v = 0.4
		}
		add(v)
		if v == 1 {
			c.contextReasons = append(c.contextReasons, reason{0.7, "você quis um filme mais moderno",
				fmt.Sprintf("Época: você pediu um filme mais moderno, e este é de %d.", c.year)})
		}
	case "classic":
		v := 0.0
		if s.isAcclaimedClassic(c) {
			v = 1
		} else if s.isOld(c) {
			v = 0.5
		}
		add(v)
		if v == 1 {
			c.contextReasons = append(c.contextReasons, reason{0.9, fmt.Sprintf("você quis um clássico, e este é um clássico reconhecido de %d", c.year),
				fmt.Sprintf("Clássico reconhecido: de %d, com nota %s e %s votos no TMDB.", c.year, decimal(c.VoteAverage), thousands(c.VoteCount))})
		}
	case "surprise":
		// Época surpresa: favorece as décadas que menos aparecem no que a pessoa gostou.
		// Sem histórico de décadas, todas valem igual (nada é presumido).
		v := 0.5
		if s.taste.maxDecade > 0 && c.year > 0 {
			v = 1 - s.taste.decadeAffinity(c.year)
		}
		add(v)
		if v >= 0.8 && s.taste.maxDecade > 0 {
			c.contextReasons = append(c.contextReasons, reason{0.7, fmt.Sprintf("você pediu uma época surpresa, e filmes dos anos %d quase não aparecem no seu diário", decade(c.year)),
				fmt.Sprintf("Época surpresa: filmes dos anos %d quase não aparecem entre os que você curtiu.", decade(c.year))})
		}
	}
	switch a.Discover {
	case "similar":
		v := s.taste.genreAffinity(c.genres)
		add(v)
	case "acclaimed":
		v := 0.0
		if s.isAcclaimed(c) {
			v = 1
		} else if c.VoteCount >= 500 && c.VoteAverage >= 7.2 {
			v = 0.5
		}
		add(v)
		if v == 1 {
			c.contextReasons = append(c.contextReasons, reason{0.8, "você queria um filme aclamado",
				fmt.Sprintf("Aclamado: nota %s com %s votos no TMDB.", decimal(c.VoteAverage), thousands(c.VoteCount))})
		}
	case "obscure":
		v := 0.0
		if c.VoteCount < s.cfg.ObscureMaxVotes/3 {
			v = 1
		} else if c.VoteCount < s.cfg.ObscureMaxVotes {
			v = 0.6
		}
		add(v)
		if v > 0 {
			c.contextReasons = append(c.contextReasons, reason{0.8, "você queria uma obra pouco conhecida",
				fmt.Sprintf("Pouco conhecido: só %s votos no TMDB, com nota %s.", thousands(c.VoteCount), decimal(c.VoteAverage))})
		}
	case "foreign":
		v := boolScore(!s.taste.mainLanguages()[c.OriginalLanguage])
		add(v)
		if v == 1 {
			c.contextReasons = append(c.contextReasons, reason{0.8, "você queria um filme de outra cultura, e este é falado em " + languageName(c.OriginalLanguage),
				fmt.Sprintf("Outra cultura: idioma original %s.", languageName(c.OriginalLanguage))})
		}
	case "outside":
		v := 1 - s.taste.familiarity(c.genres)
		add(v)
		if v >= 0.6 && s.taste.Films > 0 {
			c.contextReasons = append(c.contextReasons, reason{0.8, "você quis sair da zona de conforto",
				"Fora da zona de conforto: os gêneros dele aparecem pouco no seu diário."})
		}
	}
	if d, ok := Durations[a.Time]; ok && c.details != nil && c.details.Runtime != nil {
		c.contextReasons = append(c.contextReasons, reason{0.5, fmt.Sprintf("cabe no seu tempo (%d min)", *c.details.Runtime),
			fmt.Sprintf("Duração: %d min, dentro de %s.", *c.details.Runtime, d.Label)})
	}
	if parts == 0 {
		c.context = 0
		return
	}
	c.context = sum / float64(parts)
}

// scoreDiscovery: novidade em relação ao diário e variedade em relação aos últimos sorteios.
func (s *scorer) scoreDiscovery(c *candidate) {
	t := s.taste
	c.discoveryReasons = nil
	genreNovelty := 1 - t.familiarity(c.genres)
	decadeNovelty := 1 - t.decadeAffinity(c.year)
	if t.maxDecade == 0 {
		decadeNovelty = 0.5
	}
	langNovelty := 0.5
	if len(t.LanguageShare) > 0 {
		langNovelty = 1 - t.languageAffinity(c.OriginalLanguage)
	}
	popNovelty := 1 - clamp01(math.Log10(math.Max(1, c.Popularity))/math.Log10(300))

	variety := 1.0
	if len(s.recentGenres) > 0 && len(c.genres) > 0 {
		repeated := 0
		for _, g := range c.genres {
			if s.recentGenres[g] > 0 {
				repeated++
			}
		}
		variety = 1 - float64(repeated)/float64(len(c.genres))
	}
	c.discovery = 0.3*genreNovelty + 0.15*decadeNovelty + 0.15*langNovelty + 0.15*popNovelty + 0.25*variety

	if t.Films >= 5 && genreNovelty >= 0.7 {
		c.discoveryReasons = append(c.discoveryReasons, reason{genreNovelty * 0.6,
			"foge um pouco dos seus hábitos",
			"Descoberta: os gêneros dele aparecem pouco no seu diário."})
	}
	if c.VoteCount > 0 && c.VoteCount < s.cfg.ObscureMaxVotes/3 && s.answers.Discover != "obscure" {
		c.discoveryReasons = append(c.discoveryReasons, reason{0.4, "é uma obra menos conhecida",
			fmt.Sprintf("Menos conhecido: %s votos no TMDB.", thousands(c.VoteCount))})
	}
}

func (s *scorer) total(c *candidate, w Weights) {
	c.total = (w.Affinity*c.affinity+w.Context*c.context+w.Discovery*c.discovery)/(w.Affinity+w.Context+w.Discovery) + c.jitter
}

func intersects(a, b []int) bool {
	for _, x := range a {
		if slices.Contains(b, x) {
			return true
		}
	}
	return false
}

func boolScore(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

func joinTitles(titles []string) string {
	switch len(titles) {
	case 0:
		return ""
	case 1:
		return titles[0]
	default:
		return strings.Join(titles[:len(titles)-1], ", ") + " e " + titles[len(titles)-1]
	}
}

func languageName(code string) string {
	if name, ok := languageNames[code]; ok {
		return name
	}
	return strings.ToUpper(code)
}

// thousands formata 12345 como "12.345".
func thousands(n int) string {
	s := fmt.Sprintf("%d", n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// decimal formata 8.3 como "8,3" (vírgula decimal, como no resto do site).
func decimal(v float64) string {
	return strings.Replace(fmt.Sprintf("%.1f", v), ".", ",", 1)
}
