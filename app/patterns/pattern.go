package patterns

import "unicode"

type ElementType int

const (
	LiteralChar ElementType = iota
	DigitSymbol
	AlphaNumericChar
	CharacterGroup
	StartOfString
	EndOfString
)

type Quantifier int

const (
	ExactlyOnce Quantifier = iota
	OneOrMoreTimes
)

type CharacterMatcher interface {
	IsMatching(r rune) bool
}

type Pattern []PatternElement

type PatternElement struct {
	Type        ElementType
	CharMatcher CharacterMatcher
	Quantifier  Quantifier
}

type SingleCharMatcher struct {
	R rune
}

func (scm SingleCharMatcher) IsMatching(r rune) bool {
	return scm.R == r
}

type DigitsMatcher struct{}

func (dm DigitsMatcher) IsMatching(r rune) bool {
	return unicode.IsDigit(r)
}

type AlphaNumericMatcher struct{}

func (anm AlphaNumericMatcher) IsMatching(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

type CharacterGroupMatcher struct {
	RuneSet  map[rune]struct{}
	Negative bool
}

func NewCharacterGroupMatcher(runes []rune, negative bool) CharacterGroupMatcher {
	runeSet := make(map[rune]struct{})
	for _, r := range runes {
		runeSet[r] = struct{}{}
	}
	return CharacterGroupMatcher{RuneSet: runeSet, Negative: negative}
}

func (cgm CharacterGroupMatcher) IsMatching(r rune) bool {
	_, inSet := cgm.RuneSet[r]
	return inSet != cgm.Negative
}

type DummyMatcher struct{}

func (dm DummyMatcher) IsMatching(r rune) bool {
	return false
}
