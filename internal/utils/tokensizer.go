package utils

import (
	"strings"
	"unicode"

	"github.com/kljensen/snowball"

)

func analyze(text string) []string {
	tokens := tokenize(text)
	tokens = lowercaseFilter(tokens)
	tokens = stopwordFilter(tokens)
	tokens = stemmerFilter(tokens)
	return tokens
}

func tokenize(text string) []string {
	tokens := strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsPunct(r)
	})

	return tokens
}

func lowercaseFilter(text []string) []string {
	r := make([]string, len(text))

	for i, token := range text {
		r[i] = strings.ToLower(token)
	}

	return r
}

func stopwordFilter(tokens []string) []string {
	stopwords := map[string]struct{}{
		"a": {}, "about": {}, "an": {}, "and": {}, "are": {}, "as": {},
		"at": {}, "be": {}, "by": {}, "for": {}, "from": {}, "how": {},
		"i": {}, "in": {}, "is": {}, "it": {}, "of": {}, "on": {},
		"or": {}, "that": {}, "the": {}, "this": {}, "to": {}, "was": {},
		"what": {}, "when": {}, "where": {}, "who": {}, "will": {}, "with": {},
	}

	r := make([]string, 0 , len(tokens))

	for _ , token := range tokens {
		if _, exists := stopwords[token]; !exists{
           r = append(r, token)
		}
	}

	return r
}

func stemmerFilter(token []string) []string{
	r := make([]string, len(token))
	for i , token := range token {
		stem , _ :=   snowball.Stem(token, "english", true)
		r[i] = stem
	}

	return r
}
