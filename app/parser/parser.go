package parser

import (
	"fmt"
	"slices"
	"strconv"
	"unicode"

	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

type Parser struct {
	Runes      []rune
	Pos        int
	GroupCount int
}

func NewParser(regex string) Parser {
	runes := []rune(regex)
	return Parser{Runes: runes, Pos: 0}
}

func (p *Parser) Parse() (patterns.Pattern, error) {
	pattern := make(patterns.Pattern, 0)

	for p.Pos < len(p.Runes) {
		current := p.Runes[p.Pos]

		var err error
		var element *patterns.PatternElement
		switch current {
		case '\\':
			p.Pos += 1
			element, err = p.matchEcapeSeq()
		case '[':
			p.Pos += 1
			element, err = p.matchCharacterGroup()
		case '^':
			element = &patterns.PatternElement{
				Type:        patterns.StartOfString,
				CharMatcher: patterns.DummyMatcher{},
			}
		case '$':
			element = &patterns.PatternElement{
				Type:        patterns.EndOfString,
				CharMatcher: patterns.DummyMatcher{},
			}
		case '.':
			element = &patterns.PatternElement{
				Type:        patterns.Wildcard,
				CharMatcher: patterns.WildcardMatcher{},
			}
		case '(':
			p.Pos += 1
			alternatives, err := p.extractAlternatives()
			if err != nil {
				return nil, err
			}
			altPatterns := make([]patterns.Pattern, 0)
			for _, subRegex := range alternatives {
				subParser := NewParser(subRegex)
				subPattern, err := subParser.Parse()
				if err != nil {
					return nil, err
				}
				altPatterns = append(altPatterns, subPattern)
			}
			p.GroupCount += 1
			element = &patterns.PatternElement{
				Type:         patterns.Alternatives,
				CharMatcher:  patterns.DummyMatcher{},
				Alternatives: altPatterns,
				GroupNumber:  p.GroupCount,
			}
		default:
			element = &patterns.PatternElement{
				Type:        patterns.LiteralChar,
				CharMatcher: patterns.SingleCharMatcher{R: current},
			}
		}

		if err != nil {
			return nil, err
		}
		p.Pos += 1
		if p.Pos < len(p.Runes) {
			switch p.Runes[p.Pos] {
			case '+':
				extraElement := patterns.PatternElement{
					Type:         element.Type,
					CharMatcher:  element.CharMatcher,
					Quantifier:   patterns.ExactlyOnce,
					Alternatives: slices.Clone(element.Alternatives),
				}
				pattern = append(pattern, extraElement)

				element.Quantifier = patterns.ZeroOrMoreTimes
				p.Pos += 1
			case '*':
				element.Quantifier = patterns.ZeroOrMoreTimes
				p.Pos += 1
			case '?':
				element.Quantifier = patterns.ZeroOrOnce
				p.Pos += 1
			}
		}

		pattern = append(pattern, *element)

	}

	return pattern, nil
}

func (p *Parser) extractAlternatives() ([]string, error) {
	parts := make([]string, 0)
	part := make([]rune, 0)

	nestingLevel := 0
outerLoop:
	for p.Pos < len(p.Runes) {
		switch p.Runes[p.Pos] {
		case '(':
			nestingLevel += 1
			part = append(part, '(')
		case ')':
			if nestingLevel < 1 {
				break outerLoop
			}
			nestingLevel -= 1
			part = append(part, ')')
		case '|':
			if nestingLevel == 0 {
				parts = append(parts, string(part))
				part = make([]rune, 0)
			} else {
				part = append(part, '|')
			}
		default:
			part = append(part, p.Runes[p.Pos])
		}
		p.Pos += 1
	}

	if p.Pos >= len(p.Runes) || p.Runes[p.Pos] != ')' {
		return nil, fmt.Errorf("reached EOF looking for alternatives")
	}
	if len(part) > 0 {
		parts = append(parts, string(part))
	}
	return parts, nil
}

func (p *Parser) matchEcapeSeq() (*patterns.PatternElement, error) {
	if p.Pos >= len(p.Runes) {
		return nil, p.unsupportedError()
	}

	var charMatcher patterns.CharacterMatcher
	var patternType patterns.ElementType
	var backreferenceNumber int

	switch r := p.Runes[p.Pos]; {
	case r == 'd':
		patternType = patterns.DigitSymbol
		charMatcher = patterns.DigitsMatcher{}
	case r == 'w':
		patternType = patterns.AlphaNumericChar
		charMatcher = patterns.AlphaNumericMatcher{}
	case unicode.IsDigit(r):
		numberRunes := make([]rune, 0)
		for p.Pos < len(p.Runes) && unicode.IsDigit(p.Runes[p.Pos]) {
			numberRunes = append(numberRunes, p.Runes[p.Pos])
			p.Pos += 1
		}
		p.Pos -= 1
		parsedNumber, err := strconv.Atoi(string(numberRunes))
		if err != nil {
			return nil, fmt.Errorf("failed to parse backreference number")
		}
		patternType = patterns.Backreference
		charMatcher = patterns.DummyMatcher{}
		backreferenceNumber = parsedNumber
	default:
		patternType = patterns.LiteralChar
		charMatcher = patterns.SingleCharMatcher{R: p.Runes[p.Pos]}
	}

	element := patterns.PatternElement{
		Type:                patternType,
		CharMatcher:         charMatcher,
		BackreferenceNumber: backreferenceNumber,
	}
	return &element, nil
}

func (p *Parser) matchCharacterGroup() (*patterns.PatternElement, error) {
	runes := make([]rune, 0)
	negative := false

	if p.Runes[p.Pos] == '^' {
		negative = true
		p.Pos += 1
	}

	for p.Pos < len(p.Runes) && p.Runes[p.Pos] != ']' {
		runes = append(runes, p.Runes[p.Pos])
		p.Pos += 1
	}

	if p.Pos < len(p.Runes) && p.Runes[p.Pos] == ']' {
		element := patterns.PatternElement{
			Type:        patterns.CharacterGroup,
			CharMatcher: patterns.NewCharacterGroupMatcher(runes, negative),
		}
		return &element, nil
	}
	return nil, p.unsupportedError()
}

func (p *Parser) unsupportedError() error {
	return fmt.Errorf("unsupported pattern: %q", string(p.Runes))
}
