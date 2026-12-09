// Package catalog valida e confere listas de filmes antes de importá-las para o diário.
package catalog

import (
	"strconv"
	"strings"
	"unicode"
)

var accentFold = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'å': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o', 'ø': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u',
	'ç': 'c', 'ñ': 'n', 'ý': 'y', 'ÿ': 'y',
}

// NormalizeTitle reduz um título à forma usada para comparar: minúsculas, sem acentos,
// "&" como "e", sem pontuação e com espaços simples. "Karatê Kid" e "Karate Kid" ficam iguais;
// o ano é que os separa (veja Key).
func NormalizeTitle(title string) string {
	var b strings.Builder
	space := false
	for _, r := range strings.ToLower(title) {
		if folded, ok := accentFold[r]; ok {
			r = folded
		}
		if r == '&' {
			if b.Len() > 0 && !space {
				b.WriteByte(' ')
			}
			b.WriteString("e ")
			space = true
			continue
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			space = false
		} else if b.Len() > 0 && !space {
			b.WriteByte(' ')
			space = true
		}
	}
	return strings.TrimSpace(b.String())
}

// Key identifica um filme por título normalizado e ano (0 = ano desconhecido).
func Key(title string, year int) string {
	return NormalizeTitle(title) + "|" + strconv.Itoa(year)
}
