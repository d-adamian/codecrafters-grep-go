package matcher

import (
	"unicode"
	"unicode/utf8"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

// TODO: introduce type holding line context

func MatchLine(line []byte, regex string) (bool, error) {
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	if err != nil {
		return false, err
	}

	return MatchPattern(line, pattern)
}

func MatchPattern(line []byte, p *patterns.Pattern) (bool, error) {
	var ok bool
	switch p.Type {
	case patterns.DigitSymbol:
		ok = matchDigit(line)
	case patterns.LiteralChar:
		r, _ := utf8.DecodeRuneInString(p.Value)
		ok = matchLiteralChar(line, r)
	case patterns.AlphaNumericChar:
		ok = matchAlphaNumericChar(line)
	case patterns.CharacterGroup:
		ok = matchCharacterGroup(line, p.CharMatcher)
	}
	return ok, nil
}

func matchCharacterGroup(line []byte, matcher patterns.CharacterMatcher) bool {
	return matchByPredicate(line, matcher.IsMatching)
}

func matchByPredicate(line []byte, predicate func(rune) bool) bool {
	currentSlice := line
	for len(currentSlice) > 0 {
		r, size := utf8.DecodeRune(currentSlice)
		if predicate(r) {
			return true
		}
		currentSlice = currentSlice[size:]
	}
	return false
}

func matchDigit(line []byte) bool {
	return matchByPredicate(line, unicode.IsDigit)
}

func matchLiteralChar(line []byte, lookupRune rune) bool {
	return matchByPredicate(line, func(r rune) bool { return r == lookupRune })
}

func matchAlphaNumericChar(line []byte) bool {
	return matchByPredicate(line, func(r rune) bool {
		return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
	})
}
