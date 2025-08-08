package matcher

import (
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
	runes := []rune(string(m.Line))
	startPos := 0
	for startPos < len(runes) {
		currentPos := startPos
		isMatching := true
		for _, patternElement := range m.Pattern {
			if currentPos >= len(runes) {
				if patternElement.Type == patterns.EndOfString {
					isMatching = true
				} else {
					isMatching = false
				}
				break
			}

			if patternElement.Type == patterns.StartOfString {
				if startPos > 0 {
					isMatching = false
					break
				} else {
					continue
				}
			}

			elementMatched, shift := m.matchesRegularPatternElement(patternElement, runes, currentPos)
			if !elementMatched {
				isMatching = false
				break
			}

			currentPos += shift
		}

		if isMatching {
			return true
		}

		startPos += 1
	}
	return false
}

func (m *Matcher) matchesRegularPatternElement(element patterns.PatternElement, runes []rune, currentPos int) (bool, int) {
	switch element.Quantifier {
	case patterns.ExactlyOnce:
		r := runes[currentPos]
		if !element.CharMatcher.IsMatching(r) {
			return false, 0
		}
		return true, 1
	case patterns.OneOrMoreTimes:
		numMatched := 0
		for element.CharMatcher.IsMatching(runes[currentPos+numMatched]) {
			numMatched += 1
		}
		return numMatched > 0, numMatched
	}
	return false, 0
}
