package matcher

import (
	"bytes"
	"unicode"
	"unicode/utf8"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

// TODO: introduce type holding line context
// TODO: move calling parser to main.go

func MatchLine(line []byte, regex string) (bool, error) {
	pattern, err := parser.ParseRegex(regex)
	if err != nil {
		return false, err
	}

	return MatchPattern(line, pattern)
}

func MatchPattern(line []byte, p *patterns.Pattern) (bool, error){
	var ok bool
	switch p.Type {
	case patterns.DigitSymbol:
		ok = matchDigit(line)
	case patterns.LiteralChar:
		ok = matchLiteralChar(line, p.Value)
	}
	return ok, nil
}

func matchDigit(line[] byte) bool {
	currentSlice := line
	for len(currentSlice) > 0 {
		r, size := utf8.DecodeRune(currentSlice)
		if unicode.IsDigit(r) {
			return true
		}
		currentSlice = currentSlice[size:]
	}
	return false
}

func matchLiteralChar(line []byte, char string) bool {
	return bytes.ContainsAny(line, char)
}