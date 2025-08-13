package parser

import (
	"fmt"

	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

type Parser struct {
	Runes []rune
	Pos   int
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
					Type:        element.Type,
					CharMatcher: element.CharMatcher,
					Quantifier:  patterns.ExactlyOnce,
				}
				pattern = append(pattern, extraElement)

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

func (p *Parser) matchEcapeSeq() (*patterns.PatternElement, error) {
	if p.Pos >= len(p.Runes) {
		return nil, p.unsupportedError()
	}

	var charMatcher patterns.CharacterMatcher
	var patternType patterns.ElementType

	switch p.Runes[p.Pos] {
	case 'd':
		patternType = patterns.DigitSymbol
		charMatcher = patterns.DigitsMatcher{}
	case 'w':
		patternType = patterns.AlphaNumericChar
		charMatcher = patterns.AlphaNumericMatcher{}
	default:
		patternType = patterns.LiteralChar
		charMatcher = patterns.SingleCharMatcher{R: p.Runes[p.Pos]}
	}

	element := patterns.PatternElement{
		Type:        patternType,
		CharMatcher: charMatcher,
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
