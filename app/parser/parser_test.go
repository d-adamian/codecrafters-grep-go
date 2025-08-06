package parser_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedPattern(t *testing.T) {
	p := parser.NewParser("????????")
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
	}

	for _, tt := range tests {
		t.Run(tt.regex, func(t *testing.T) {
			p := parser.NewParser(tt.regex)
			pattern, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, tt.elementType, pattern.Type)
			assert.Equal(t, tt.matcher, pattern.CharMatcher)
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
			assert.Equal(t, patterns.CharacterGroup, pattern.Type)
			charMatcher, ok := pattern.CharMatcher.(patterns.CharacterGroupMatcher)
			assert.Equal(t, true, ok)
			assert.Equal(t, tt.negative, charMatcher.Negative)
			for _, r := range tt.charSet {
				assert.Contains(t, charMatcher.RuneSet, r)
			}
			assert.Equal(t, len(charMatcher.RuneSet), 3)
		})
	}
}
