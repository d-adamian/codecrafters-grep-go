package matcher

import (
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
	ok := matchUsingMatcher(line, p.CharMatcher)
	return ok, nil
}

func matchUsingMatcher(line []byte, matcher patterns.CharacterMatcher) bool {
	currentSlice := line
	for len(currentSlice) > 0 {
		r, size := utf8.DecodeRune(currentSlice)
		if matcher.IsMatching(r) {
			return true
		}
		currentSlice = currentSlice[size:]
	}
	return false
}
