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

func (p *Parser) Parse() (*patterns.Pattern, error) {
	if p.Runes[p.Pos] == '\\' {
		p.Pos += 1
		return p.matchEcapeSeq()
	}

	if p.Runes[p.Pos] == '[' {
		p.Pos += 1
		return p.matchCharacterGroup()
	}

	if len(p.Runes) > 1 {
		return nil, p.unsupportedError()
	}
	r := p.Runes[p.Pos]
	pattern := patterns.Pattern{
		Type:        patterns.LiteralChar,
		CharMatcher: patterns.SingleCharMatcher{R: r},
	}
	return &pattern, nil
}

func (p *Parser) matchEcapeSeq() (*patterns.Pattern, error) {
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
		return nil, p.unsupportedError()
	}

	return &patterns.Pattern{
		Type:        patternType,
		CharMatcher: charMatcher,
	}, nil
}

func (p *Parser) matchCharacterGroup() (*patterns.Pattern, error) {
	runes := make([]rune, 0)
	negative := false

	if p.Runes[p.Pos] == '^' {
		negative = true
		p.Pos += 1
	}

	for p.Runes[p.Pos] != ']' {
		runes = append(runes, p.Runes[p.Pos])
		p.Pos += 1
	}

	if p.Runes[p.Pos] == ']' {
		return &patterns.Pattern{
			Type:        patterns.CharacterGroup,
			CharMatcher: patterns.NewCharacterGroupMatcher(runes, negative),
		}, nil
	}
	return nil, p.unsupportedError()
}

func (p *Parser) unsupportedError() error {
	return fmt.Errorf("Unsupported pattern: %q", string(p.Runes))
}
