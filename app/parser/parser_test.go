package parser_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedPattern(t *testing.T) {
	p := parser.NewParser("[[[[[")
	_, err := p.Parse()
	require.Error(t, err)
}

func TestSingleElement(t *testing.T) {
	tests := []struct {
		regex       string
		elementType patterns.ElementType
		matcher     patterns.CharacterMatcher
	}{
		{"a", patterns.LiteralChar, patterns.SingleCharMatcher{R: 'a'}},
		{"\\d", patterns.DigitSymbol, patterns.DigitsMatcher{}},
		{"\\w", patterns.AlphaNumericChar, patterns.AlphaNumericMatcher{}},
		{"\\\\", patterns.LiteralChar, patterns.SingleCharMatcher{R: '\\'}},
		{"^", patterns.StartOfString, patterns.DummyMatcher{}},
		{"\\^", patterns.LiteralChar, patterns.SingleCharMatcher{R: '^'}},
		{"$", patterns.EndOfString, patterns.DummyMatcher{}},
	}

	for _, tt := range tests {
		t.Run(tt.regex, func(t *testing.T) {
			p := parser.NewParser(tt.regex)
			pattern, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, 1, len(pattern))
			element := pattern[0]
			assert.Equal(t, tt.elementType, element.Type)
			assert.Equal(t, tt.matcher, element.CharMatcher)
		})
	}
}

func TestCharacterGroup(t *testing.T) {
	tests := []struct {
		regex    string
		charSet  string
		negative bool
	}{
		{"[abc]", "abc", false},
		{"[^cde]", "cde", true},
	}

	for _, tt := range tests {
		t.Run(tt.regex, func(t *testing.T) {
			p := parser.NewParser(tt.regex)
			pattern, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, 1, len(pattern))
			element := pattern[0]
			assert.Equal(t, patterns.CharacterGroup, element.Type)
			charMatcher, ok := element.CharMatcher.(patterns.CharacterGroupMatcher)
			assert.Equal(t, true, ok)
			assert.Equal(t, tt.negative, charMatcher.Negative)
			for _, r := range tt.charSet {
				assert.Contains(t, charMatcher.RuneSet, r)
			}
			assert.Equal(t, len(charMatcher.RuneSet), 3)
		})
	}
}

func TestSequence(t *testing.T) {
	tests := []struct {
		regex    string
		matchers []patterns.CharacterMatcher
	}{
		{"ab", []patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.SingleCharMatcher{R: 'b'}}},
	}

	for _, tt := range tests {
		t.Run(tt.regex, func(t *testing.T) {
			p := parser.NewParser(tt.regex)
			pattern, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, len(tt.matchers), len(pattern))
		})
	}
}
