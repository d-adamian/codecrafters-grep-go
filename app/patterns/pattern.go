package patterns

import "slices"

type ElementType int

const (
	LiteralChar ElementType = iota
	DigitSymbol
	AlphaNumericChar
	CharacterGroup
)

type CharacterMatcher interface {
	IsMatching(r rune) bool
}

type Pattern struct {
	Type ElementType
	Value string
	CharMatcher CharacterMatcher
}

type SingleCharMatcher struct{
	R rune
}

func (scm *SingleCharMatcher) IsMatching(r rune) bool {
	return scm.R == r
}

type CharacterGroupMatcher struct{
	Runes []rune
}

func (cgm *CharacterGroupMatcher) IsMatching(r rune) bool {
	// TODO: use set for efficiency
	return slices.Contains(cgm.Runes, r)
}

