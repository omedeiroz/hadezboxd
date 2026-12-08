// Package recommend escolhe o próximo filme do sorteio do Hadezbox.
//
// # Como funciona
//
//  1. Restrições explícitas viram filtros, nunca pesos: filmes já assistidos ou favoritos,
//     gêneros que a pessoa quer evitar hoje, a duração pedida e um intervalo de anos marcado
//     como obrigatório no perfil. Um filme que viola uma delas nunca é sorteado.
//  2. Preferências do momento que são "quase restrições" (clima, época de hoje, intensidade)
//     filtram a lista enquanto houver candidatos; se nada sobrar, são flexibilizadas uma a uma
//     e o resultado avisa quais foram (nada é ignorado em silêncio). A época respondida hoje
//     (moderno, clássico, qualquer época, surpresa) substitui a preferência de época do perfil
//     só neste sorteio; o perfil não é alterado e o intervalo obrigatório continua valendo.
//     Favoritos do perfil que não estão no diário também contam como gosto (só em memória).
//  3. Cada candidato restante recebe uma nota de 0 a 1 em três eixos:
//     - afinidade: gêneros, diretores, atores, décadas e idiomas do que a pessoa curtiu,
//     favoritou ou avaliou bem; a preferência permanente de época; e a qualidade no TMDB;
//     - contexto: o quanto atende às respostas do questionário de hoje;
//     - descoberta: o quanto foge do que a pessoa já assiste e dos últimos sorteios.
//     A nota final é a soma ponderada (Weights). Com pouco histórico, a afinidade fica neutra
//     e pesam a qualidade e a descoberta.
//  4. Os melhores colocados são conferidos com os detalhes do TMDB (duração, elenco, direção)
//     e um deles é sorteado com probabilidade proporcional à nota (SelectionExponent): o melhor
//     tem mais chance, mas não é sempre o mesmo.
//
// Os números abaixo são um ponto de partida razoável, não valores universais: ajuste-os
// depois de testar com históricos reais.
package recommend

// Weights distribui a nota final entre os três eixos. A soma não precisa dar 1.
type Weights struct {
	Affinity  float64
	Context   float64
	Discovery float64
}

// AffinityWeights distribui o eixo de afinidade entre os sinais de gosto.
type AffinityWeights struct {
	Genre    float64 // gêneros curtidos e bem avaliados (ou mal avaliados, que contam contra)
	People   float64 // diretores e atores recorrentes nos filmes de que a pessoa gostou
	Decade   float64 // décadas dos filmes de que gostou (pequeno: a época é tratada à parte)
	Language float64 // idiomas originais dos filmes de que gostou
	Quality  float64 // nota no TMDB, puxada para a média quando há poucos votos
	Era      float64 // preferência permanente de época
}

type Config struct {
	// Com respostas no questionário: a hipótese inicial pedida (60/25/15).
	Answered Weights
	// Sem nenhuma resposta: o peso do contexto vai para afinidade e descoberta.
	Unanswered Weights
	// "Surpreenda-me": dispensa o questionário e dá mais espaço à descoberta.
	Surprise Weights

	Affinity AffinityWeights

	// Época.
	ModernYears        int     // "moderno" = lançado nos últimos N anos
	ClassicMinAge      int     // "antigo" = lançado há pelo menos N anos
	AcclaimedMinVotes  int     // "clássico reconhecido" = antigo, com muitos votos…
	AcclaimedMinRating float64 // …e nota alta no TMDB

	// Obra "pouco conhecida": menos votos que isso no TMDB.
	ObscureMaxVotes int

	// No "Surpreenda-me", descarta (se houver alternativa) filmes cuja afinidade de gênero
	// fique abaixo disso: descoberta não pode virar "gêneros que a pessoa avalia mal".
	SurpriseMinGenreAffinity float64

	// Quantos candidatos conferir nos detalhes do TMDB e entre quantos sortear no fim.
	Shortlist int
	Finalists int
	// Limite de filmes conferidos nos detalhes por sorteio (em lotes de Shortlist). Os primeiros
	// lotes quase sempre bastam; o limite só pesa quando muitos candidatos falham (sem duração,
	// sem detalhes), e evita um sorteio lento demais. Os detalhes ficam em cache no serviço.
	MaxDetailChecks int
	// Expoente aplicado à nota na hora de sortear: maior = mais previsível.
	SelectionExponent float64
	// Variação aleatória somada à nota antes de ordenar (0 a Jitter). Sem ela, a ordem dos
	// primeiros seria sempre a mesma e uma preferência ("priorizar modernos") viraria exclusão.
	Jitter float64

	// Quantos sorteios recentes considerar para variar gêneros.
	RecentForVariety int
}

// DefaultConfig é a configuração usada pelo servidor.
var DefaultConfig = Config{
	Answered:   Weights{Affinity: 0.60, Context: 0.25, Discovery: 0.15},
	Unanswered: Weights{Affinity: 0.75, Context: 0, Discovery: 0.25},
	Surprise:   Weights{Affinity: 0.55, Context: 0, Discovery: 0.45},

	Affinity: AffinityWeights{Genre: 0.38, People: 0.17, Decade: 0.07, Language: 0.05, Quality: 0.18, Era: 0.15},

	ModernYears:        15,
	ClassicMinAge:      25,
	AcclaimedMinVotes:  1000,
	AcclaimedMinRating: 7.5,

	ObscureMaxVotes: 1500,

	SurpriseMinGenreAffinity: 0.3,

	Shortlist:         6,
	Finalists:         4,
	MaxDetailChecks:   60,
	SelectionExponent: 3,
	Jitter:            0.1,

	RecentForVariety: 3,
}

// IDs de gêneros do TMDB (estáveis; os nomes vêm em português da API).
const (
	GenreAction      = 28
	GenreAdventure   = 12
	GenreAnimation   = 16
	GenreComedy      = 35
	GenreCrime       = 80
	GenreDocumentary = 99
	GenreDrama       = 18
	GenreFamily      = 10751
	GenreFantasy     = 14
	GenreHistory     = 36
	GenreHorror      = 27
	GenreMusic       = 10402
	GenreMystery     = 9648
	GenreRomance     = 10749
	GenreSciFi       = 878
	GenreTVMovie     = 10770
	GenreThriller    = 53
	GenreWar         = 10752
	GenreWestern     = 37
)

// Moods: o "clima de hoje" e os gêneros que o representam.
var Moods = map[string]struct {
	Label  string
	Genres []int
}{
	"suspense": {"suspense e mistério", []int{GenreMystery, GenreThriller, GenreCrime}},
	"reflexao": {"reflexão e histórias complexas", []int{GenreDrama, GenreSciFi, GenreHistory, GenreMystery}},
	"leve":     {"diversão e leveza", []int{GenreComedy, GenreAnimation, GenreFamily, GenreMusic}},
	"acao":     {"ação e aventura", []int{GenreAction, GenreAdventure, GenreWestern, GenreWar}},
	"drama":    {"drama e emoção", []int{GenreDrama, GenreRomance, GenreHistory}},
	"terror":   {"terror e tensão", []int{GenreHorror, GenreThriller}},
	"romance":  {"romance", []int{GenreRomance}},
	// "diferente" não tem gêneros fixos: vale o que a pessoa menos assiste.
	"diferente": {"algo diferente", nil},
}

// Intensidade estimada pelos gêneros (heurística documentada, não um dado do TMDB):
// pesado = terror, thriller, crime ou guerra; leve = comédia, animação, família ou música
// sem nenhum gênero pesado nem drama; o resto é moderado.
var (
	heavyGenres = []int{GenreHorror, GenreThriller, GenreCrime, GenreWar}
	lightGenres = []int{GenreComedy, GenreAnimation, GenreFamily, GenreMusic}
)

// Durações do questionário, em minutos (0 = sem limite).
var Durations = map[string]struct {
	Label    string
	Min, Max int
}{
	"short":  {"até 90 minutos", 1, 90},
	"medium": {"de 90 a 120 minutos", 90, 120},
	"long":   {"mais de 120 minutos", 121, 0},
}

// Idiomas sorteados quando a pessoa pede um filme de outro país ou cultura.
var foreignLanguages = []string{"ja", "ko", "fr", "it", "es", "de", "sv", "da", "fa", "hi", "zh", "ru", "pl", "tr", "pt"}

var languageNames = map[string]string{
	"en": "inglês", "pt": "português", "ja": "japonês", "ko": "coreano", "fr": "francês", "it": "italiano",
	"es": "espanhol", "de": "alemão", "sv": "sueco", "da": "dinamarquês", "fa": "persa", "hi": "híndi",
	"zh": "chinês", "cn": "cantonês", "ru": "russo", "pl": "polonês", "tr": "turco", "no": "norueguês",
	"nl": "holandês", "ar": "árabe", "he": "hebraico", "th": "tailandês", "hu": "húngaro", "el": "grego",
}
