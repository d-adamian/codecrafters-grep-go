package matcher

import (
	"unicode/utf8"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

type Matcher struct {
	Line     []byte
	Pattern  patterns.Pattern
	MatchPos int
}

func NewMatcher(line []byte, regex string) (*Matcher, error) {
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	if err != nil {
		return nil, err
	}
	return &Matcher{
		Line:     line,
		Pattern:  pattern,
		MatchPos: 0,
	}, nil
}

func MatchLine(line []byte, regex string) (bool, error) {
	matcher, err := NewMatcher(line, regex)
	if err != nil {
		return false, err
	}

	isMatching := matcher.MatchPattern()
	return isMatching, nil
}

func (m *Matcher) MatchPattern() bool {
	startSlice := m.Line
	for len(startSlice) > 0 {
		currentSlice := startSlice
		isMatching := true
		for _, patternElement := range m.Pattern {
			r, size := utf8.DecodeRune(currentSlice)
			if !patternElement.CharMatcher.IsMatching(r) {
				isMatching = false
				break
			}
			currentSlice = currentSlice[size:]
		}

		if isMatching {
			return true
		}

		_, size := utf8.DecodeRune(startSlice)
		startSlice = startSlice[size:]
	}
	return false
}
