package recommend

import (
	"fmt"
	"sort"
	"strings"
)

// explain monta a explicação só com as evidências registradas na pontuação do filme:
// nenhuma frase afirma um gosto que não esteja no diário ou no perfil.
func explain(s *scorer, c *candidate, mode string) (string, []string) {
	byStrength := func(list []reason) []reason {
		out := append([]reason(nil), list...)
		sort.SliceStable(out, func(i, j int) bool { return out[i].strength > out[j].strength })
		return out
	}
	ctx := byStrength(c.contextReasons)
	taste := byStrength(c.tasteReasons)
	disc := byStrength(c.discoveryReasons)

	reasons := []string{}
	for _, r := range ctx {
		reasons = append(reasons, r.detail)
	}
	for i, r := range taste {
		if i >= 3 {
			break
		}
		reasons = append(reasons, r.detail)
	}
	if len(disc) > 0 {
		reasons = append(reasons, disc[0].detail)
	}
	if c.VoteCount > 0 {
		reasons = append(reasons, fmt.Sprintf("Nota %s no TMDB, com %s votos.", decimal(c.VoteAverage), thousands(c.VoteCount)))
	}
	if s.taste.Signals < 3 {
		reasons = append(reasons, "Seu diário ainda tem poucas notas e curtidas, então pesaram mais a qualidade no TMDB e a variedade.")
	}

	var summary string
	switch {
	case mode == "surprise" && len(disc) > 0 && len(taste) > 0:
		summary = fmt.Sprintf("Uma surpresa: este filme %s, mas %s.", disc[0].clause, taste[0].clause)
	case len(ctx) > 0 && len(taste) > 0:
		summary = fmt.Sprintf("Escolhemos este filme porque %s e %s.", ctx[0].clause, taste[0].clause)
	case len(ctx) > 1:
		summary = fmt.Sprintf("Escolhemos este filme porque %s e %s.", ctx[0].clause, ctx[1].clause)
	case len(ctx) == 1:
		summary = fmt.Sprintf("Escolhemos este filme porque %s.", ctx[0].clause)
	case len(disc) > 0 && len(taste) > 0:
		summary = fmt.Sprintf("Este filme %s, mas %s.", disc[0].clause, taste[0].clause)
	case len(taste) > 1:
		summary = fmt.Sprintf("Escolhemos este filme porque %s e %s.", taste[0].clause, taste[1].clause)
	case len(taste) == 1:
		summary = fmt.Sprintf("Escolhemos este filme porque %s.", taste[0].clause)
	case len(disc) > 0:
		summary = fmt.Sprintf("Escolhemos este filme para você descobrir algo novo: ele %s.", disc[0].clause)
	case c.VoteCount >= 300:
		summary = fmt.Sprintf("Escolhemos este filme por ser bem avaliado no TMDB (nota %s, com %s votos).", decimal(c.VoteAverage), thousands(c.VoteCount))
	default:
		summary = "Escolhemos este filme para você descobrir algo novo."
	}
	if mode == "surprise" && !strings.HasPrefix(summary, "Uma surpresa") {
		// Deixa claro que foi o "Surpreenda-me"; o motivo continua sendo o mesmo, real.
		summary = "Uma surpresa! " + summary
	}
	return summary, reasons
}
