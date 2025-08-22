package patterns

import (
	"fmt"
	"unicode"
)

type ElementType int

const (
	LiteralChar ElementType = iota
	DigitSymbol
	AlphaNumericChar
	Wildcard
	CharacterGroup
	StartOfString
	EndOfString
	Alternatives
	Backreference
)

type Quantifier int

const (
	ExactlyOnce Quantifier = iota
	ZeroOrOnce
	ZeroOrMoreTimes
)

type CharacterMatcher interface {
	IsMatching(r rune) bool
}

type Pattern []PatternElement

func (p Pattern) String() string {
	return fmt.Sprintf("Pattern: %v", []PatternElement(p))
}

type PatternElement struct {
	Type                ElementType
	CharMatcher         CharacterMatcher
	Quantifier          Quantifier
	Alternatives        []Pattern
	GroupNumber         int
	BackreferenceNumber int
}

func (pe *PatternElement) String() string {
	return fmt.Sprintf(
		"PatternElement{Type=%d, CharMatcher=%s, Quantifier=%d, Alternatives=%v, GroupNumber=%v, BackreferenceNumber=%v}",
		pe.Type, pe.CharMatcher, pe.Quantifier, pe.Alternatives, pe.GroupNumber, pe.BackreferenceNumber,
	)
}

type SingleCharMatcher struct {
	R rune
}

func (scm SingleCharMatcher) IsMatching(r rune) bool {
	return scm.R == r
}

func (scm SingleCharMatcher) String() string {
	return fmt.Sprintf("SingleCharMatcher('%s')", string([]rune{scm.R}))
}

type DigitsMatcher struct{}

func (dm DigitsMatcher) IsMatching(r rune) bool {
	return unicode.IsDigit(r)
}

func (d DigitsMatcher) String() string {
	return "DigitsMatcher"
}

type AlphaNumericMatcher struct{}

func (anm AlphaNumericMatcher) IsMatching(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func (anm AlphaNumericMatcher) String() string {
	return "AlphaNumericMatcher"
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

func (cgm CharacterGroupMatcher) String() string {
	return fmt.Sprintf("CharacterGroupMatcher(runeSet=%v, negative=%v)", cgm.RuneSet, cgm.Negative)
}

type DummyMatcher struct{}

func (dm DummyMatcher) IsMatching(r rune) bool {
	return false
}

func (dm DummyMatcher) String() string {
	return "DummyMatcher"
}

type WildcardMatcher struct{}

func (wm WildcardMatcher) IsMatching(r rune) bool {
	return true
}

func (wm WildcardMatcher) String() string {
	return "WildcardMatcher"
}
