package parser_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedPattern(t *testing.T) {
	tests := []string{
		"[[[[[",
		"(()",
		"(dsf|fgdfgd()",
	}
	for _, regex := range tests {
		p := parser.NewParser(regex)
		_, err := p.Parse()
		require.Error(t, err)
	}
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
		{"\\+", patterns.LiteralChar, patterns.SingleCharMatcher{R: '+'}},
		{"\\?", patterns.LiteralChar, patterns.SingleCharMatcher{R: '?'}},
		{"^", patterns.StartOfString, patterns.DummyMatcher{}},
		{"\\^", patterns.LiteralChar, patterns.SingleCharMatcher{R: '^'}},
		{"$", patterns.EndOfString, patterns.DummyMatcher{}},
		{".", patterns.Wildcard, patterns.WildcardMatcher{}},
		{"\\.", patterns.LiteralChar, patterns.SingleCharMatcher{R: '.'}},
		{"\\(", patterns.LiteralChar, patterns.SingleCharMatcher{R: '('}},
		{"\\)", patterns.LiteralChar, patterns.SingleCharMatcher{R: ')'}},
		{"\\|", patterns.LiteralChar, patterns.SingleCharMatcher{R: '|'}},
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
			assert.Equal(t, patterns.ExactlyOnce, element.Quantifier)
			assert.Equal(t, 0, element.GroupNumber)
			assert.Equal(t, 0, element.BackreferenceNumber)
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
			assert.Equal(t, patterns.ExactlyOnce, element.Quantifier)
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
		regex       string
		matchers    []patterns.CharacterMatcher
		quantifiers []patterns.Quantifier
	}{
		{
			"ab",
			[]patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.SingleCharMatcher{R: 'b'}},
			[]patterns.Quantifier{patterns.ExactlyOnce, patterns.ExactlyOnce},
		},
		{
			"a+b",
			[]patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.SingleCharMatcher{R: 'a'}, patterns.SingleCharMatcher{R: 'b'}},
			[]patterns.Quantifier{patterns.ExactlyOnce, patterns.ZeroOrMoreTimes, patterns.ExactlyOnce},
		},
		{
			"a\\d+",
			[]patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.DigitsMatcher{}, patterns.DigitsMatcher{}},
			[]patterns.Quantifier{patterns.ExactlyOnce, patterns.ExactlyOnce, patterns.ZeroOrMoreTimes},
		},
		{
			"a\\d*",
			[]patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.DigitsMatcher{}},
			[]patterns.Quantifier{patterns.ExactlyOnce, patterns.ZeroOrMoreTimes},
		},
		{
			"a?b",
			[]patterns.CharacterMatcher{patterns.SingleCharMatcher{R: 'a'}, patterns.SingleCharMatcher{R: 'b'}},
			[]patterns.Quantifier{patterns.ZeroOrOnce, patterns.ExactlyOnce},
		},
	}

	for _, tt := range tests {
		t.Run(tt.regex, func(t *testing.T) {
			p := parser.NewParser(tt.regex)
			pattern, err := p.Parse()
			require.NoError(t, err)
			assert.Equal(t, len(tt.matchers), len(pattern))
			assert.Equal(t, len(tt.quantifiers), len(pattern))
			for i := range tt.matchers {
				assert.Equal(t, tt.matchers[i], pattern[i].CharMatcher)
				assert.Equal(t, tt.quantifiers[i], pattern[i].Quantifier)
			}
		})
	}
}

func TestAlternation(t *testing.T) {
	regex := "(cat|dog)"
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	require.NoError(t, err)
	assert.Equal(t, 1, len(pattern))

	element := pattern[0]
	assert.Equal(t, patterns.Alternatives, element.Type)
	assert.Equal(t, 2, len(element.Alternatives))
	first := element.Alternatives[0]
	assert.Equal(t, 3, len(first))
	assert.Equal(t, patterns.LiteralChar, first[0].Type)
	assert.Equal(t, patterns.SingleCharMatcher{R: 'c'}, first[0].CharMatcher)
	second := element.Alternatives[1]
	assert.Equal(t, 3, len(second))
	assert.Equal(t, patterns.LiteralChar, second[0].Type)
	assert.Equal(t, patterns.SingleCharMatcher{R: 'd'}, second[0].CharMatcher)
}

func TestAlterationWithQualifier(t *testing.T) {
	regex := "(cat)+"
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	require.NoError(t, err)

	assert.Equal(t, 2, len(pattern))
	assert.Equal(t, pattern[0].Type, pattern[1].Type)
	assert.Equal(t, pattern[0].Alternatives, pattern[1].Alternatives)
}

func TestNestedAlternation(t *testing.T) {
	regex := "(cat|d(o|oo)g)"
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	require.NoError(t, err)
	assert.Equal(t, 1, len(pattern))

	element := pattern[0]
	assert.Equal(t, patterns.Alternatives, element.Type)
	assert.Equal(t, 2, len(element.Alternatives))
	second := element.Alternatives[1]
	assert.Equal(t, 3, len(second))
	assert.Equal(t, patterns.Alternatives, second[1].Type)
	assert.Equal(t, 2, len(second[1].Alternatives))
}

func TestGroup(t *testing.T) {
	regex := "(cat) and (dog)"
	p := parser.NewParser(regex)
	pattern, err := p.Parse()
	require.NoError(t, err)
	assert.Equal(t, 7, len(pattern))

	firstGroup := pattern[0]
	assert.Equal(t, patterns.Alternatives, firstGroup.Type)
	assert.Equal(t, 1, firstGroup.GroupNumber)
	assert.Equal(t, 0, firstGroup.BackreferenceNumber)

	secondGroup := pattern[6]
	assert.Equal(t, patterns.Alternatives, secondGroup.Type)
	assert.Equal(t, 2, secondGroup.GroupNumber)
	assert.Equal(t, 0, secondGroup.BackreferenceNumber)
}

func TestBackreference(t *testing.T) {
	testCases := []struct {
		number int
		regex  string
	}{
		{1, "\\1"}, {2, "\\2"}, {3, "\\3"},
	}
	for _, tt := range testCases {
		p := parser.NewParser(tt.regex)
		pattern, err := p.Parse()
		require.NoError(t, err)
		assert.Equal(t, 1, len(pattern))

		element := pattern[0]
		assert.Equal(t, patterns.Backreference, element.Type)
		assert.Equal(t, tt.number, element.BackreferenceNumber)
		assert.Equal(t, 0, element.GroupNumber)
	}
}
