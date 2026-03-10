package main

import (
	"regexp"
	"strings"
)

var stopWords = map[string]bool{
	"the": true, "is": true, "at": true, "which": true, "on": true,
	"a": true, "an": true, "and": true, "or": true, "to": true,
	"in": true, "it": true, "of": true, "for": true, "this": true,
	"that": true, "was": true, "be": true, "with": true, "as": true,
}

var nonAlpha = regexp.MustCompile(`[^a-z\s]`)

// tokenize splits email text into cleaned word tokens
// These tokens become the xi values in P(xi | C)
func tokenize(text string) []string {
	text = strings.ToLower(text)
	text = nonAlpha.ReplaceAllString(text, " ")
	// 3. Split into words
	words := strings.Fields(text)
	// 4. Filter: remove stop words and very short words
	var tokens []string
	for _, word := range words {
		if len(word) > 2 && !stopWords[word] {
			tokens = append(tokens, word)
		}
	}

	return tokens
}
