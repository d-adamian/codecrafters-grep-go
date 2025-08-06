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
	pattern := patterns.Pattern{
		Type:  patterns.LiteralChar,
		Value: string([]rune{p.Runes[p.Pos]}),
	}
	return &pattern, nil
}

func (p *Parser) matchEcapeSeq() (*patterns.Pattern, error) {
	if p.Pos >= len(p.Runes) {
		return nil, p.unsupportedError()
	}

	var patternType patterns.ElementType

	switch p.Runes[p.Pos] {
	case 'd':
		patternType = patterns.DigitSymbol
	case 'w':
		patternType = patterns.AlphaNumericChar
	default:
		return nil, p.unsupportedError()
	}

	return &patterns.Pattern{
		Type:  patternType,
		Value: string(p.Runes[p.Pos-1 : p.Pos+1]),
	}, nil
}

func (p *Parser) matchCharacterGroup() (*patterns.Pattern, error) {
	runes := make([]rune, 0)

	for p.Runes[p.Pos] != ']' {
		runes = append(runes, p.Runes[p.Pos])
		p.Pos += 1
	}

	if p.Runes[p.Pos] == ']' {
		return &patterns.Pattern{
			Type:        patterns.CharacterGroup,
			Value:       "",
			CharMatcher: patterns.NewCharacterGroupMatcher(runes),
		}, nil
	}
	return nil, p.unsupportedError()
}

func (p *Parser) unsupportedError() error {
	return fmt.Errorf("Unsupported pattern: %q", string(p.Runes))
}
