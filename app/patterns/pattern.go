package patterns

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
	Type        ElementType
	Value       string
	CharMatcher CharacterMatcher
}

type SingleCharMatcher struct {
	R rune
}

func (scm *SingleCharMatcher) IsMatching(r rune) bool {
	return scm.R == r
}

type CharacterGroupMatcher struct {
	RuneSet map[rune]struct{}
}

func NewCharacterGroupMatcher(runes []rune) CharacterGroupMatcher {
	runeSet := make(map[rune]struct{})
	for _, r := range runes {
		runeSet[r] = struct{}{}
	}
	return CharacterGroupMatcher{RuneSet: runeSet}
}

func (cgm CharacterGroupMatcher) IsMatching(r rune) bool {
	_, inSet := cgm.RuneSet[r]
	return inSet
}
