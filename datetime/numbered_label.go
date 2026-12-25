package datetime

import (
	"regexp"

	"github.com/findyourpaths/phil/glr"
)

// numberedLabelRE matches words with a number of their own before a colon and
// a space: "Module 1: ", "Session 2 / Sesión 2: ".
var numberedLabelRE = regexp.MustCompile(`(\p{L}+)\s+\d{1,2}\s*(?:/\s*(\p{L}+)\s+\d{1,2}\s*)?:(?:\s|$)`)

// dropNumberedLabels takes out labels such as "Module 1:", whose number is
// neither a day nor an hour. A word that the grammar knows is no label, so
// "February 3: 9am" and "from 9: 30" stay as they are.
func dropNumberedLabels(input string) string {
	return numberedLabelRE.ReplaceAllStringFunc(input, func(match string) string {
		sub := numberedLabelRE.FindStringSubmatch(match)
		for _, word := range sub[1:] {
			if word != "" && wordTokens(word)[0] != IDENT {
				return match
			}
		}
		return " "
	})
}

// wordTokens returns the grammar's tokens for one word. IDENT is a word that
// the grammar has no use for.
func wordTokens(word string) []int {
	l := &datetimeLexer{}
	l.scanner = glr.NewLexerScanner(l, word)
	var tokens []int
	for {
		token := l.Lex(&yySymType{})
		if token < 0 {
			return tokens
		}
		tokens = append(tokens, token)
	}
}
