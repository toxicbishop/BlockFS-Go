package main

import (
	"errors"
	"strings"
	"unicode"
)

// start is the byte offset of the current word, or len(line) after a separator.
// Completion can use the partial word even if a quote is still open.
func lex(line string) (words []string, start int, err error) {
	var word strings.Builder
	var quote rune
	escaped := false
	start = -1
	for i, r := range line {
		if !escaped && quote == 0 && unicode.IsSpace(r) {
			if start >= 0 {
				words = append(words, word.String())
				word.Reset()
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
		switch {
		case escaped:
			word.WriteRune(r)
			escaped = false
		case r == '\\' && quote != '\'':
			escaped = true
		case r == quote && quote != 0:
			quote = 0
		case quote == 0 && (r == '\'' || r == '"'):
			quote = r
		default:
			word.WriteRune(r)
		}
	}
	if start >= 0 {
		words = append(words, word.String())
	} else {
		start = len(line)
	}
	if escaped {
		err = errors.New("unfinished escape")
	} else if quote != 0 {
		err = errors.New("unterminated quote")
	}
	return
}
