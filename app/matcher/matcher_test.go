package matcher_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/matcher"
	"github.com/stretchr/testify/assert"
)

type testCase struct {
	regex     string
	line      string
	isMatched bool
}

func checkCases(t *testing.T, tests []testCase) {
	for _, tt := range tests {
		t.Run(tt.regex+"_"+tt.line, func(t *testing.T) {
			isMatched, err := matcher.MatchLine([]byte(tt.line), tt.regex)
			assert.NoError(t, err)
			assert.Equal(t, tt.isMatched, isMatched)
		})
	}
}

func TestUnsupportedPattern(t *testing.T) {
	_, err := matcher.MatchLine([]byte(""), "[[[[")
	assert.Error(t, err)
}

func TestMatchSingleChar(t *testing.T) {
	tests := []testCase{
		{"a", "abc", true},
		{"a", "bcd", false},
	}
	checkCases(t, tests)
}

func TestMatchDigit(t *testing.T) {
	tests := []testCase{
		{"\\d", "abcd", false},
		{"\\d", "ab123cd", true},
	}
	checkCases(t, tests)
}

func TestMatchAlphaNumericChar(t *testing.T) {
	tests := []testCase{
		{"\\w", "??!!^", false},
		{"\\w", "??abc_^", true},
	}
	checkCases(t, tests)
}

func TestMatchCharacterGroup(t *testing.T) {
	tests := []testCase{
		{"[abc]", "defgh", false},
		{"[abc]", "defgbh", true},
		{"[^abc]", "defght", true},
		{"[^abc]", "abcabcab", false},
	}
	checkCases(t, tests)
}

func TestMatchSequence(t *testing.T) {
	tests := []testCase{
		// {"abc", "deabhtgabrt", false},
		{"abc", "deabcder", true},
		{"\\d apple", "3 apples", true},
	}
	checkCases(t, tests)
}

func TestMatchStartOfString(t *testing.T) {
	tests := []testCase{
		{"^abc", "1abc", false},
		{"^abc", "abc", true},
	}
	checkCases(t, tests)
}

func TestMatchEndOfString(t *testing.T) {
	tests := []testCase{
		{"dog$", "dogs", false},
		{"dog$", "dog", true},
	}
	checkCases(t, tests)
}

func TestMatchWildcard(t *testing.T) {
	tests := []testCase{
		{".", "a", true},
		{".", "b", true},
		{"a.b", "aca", false},
		{"a.b", "acb", true},
	}
	checkCases(t, tests)
}

func TestMatchOneOrMore(t *testing.T) {
	tests := []testCase{
		{"ca+ts", "cts", false},
		{"ca+ts", "cbts", false},
		{"ca+ts", "caaats", true},
		{"ca+ats", "caaats", true},
	}
	checkCases(t, tests)
}

func TestMatchZeroOrMore(t *testing.T) {
	tests := []testCase{
		{"appl.*", "apple", true},
		{"appl.*", "carrot", false},
	}
	checkCases(t, tests)
}

func TestMatchZeroOrOne(t *testing.T) {
	tests := []testCase{
		{"dog?", "cat", false},
		{"dog?", "dog", true},
		{"dog?", "dogs", true},
		{"ca?t", "act", true},
		{"appl.?", "apple", true},
	}

	checkCases(t, tests)
}

func TestMatchAlternatives(t *testing.T) {
	tests := []testCase{
		{"(dog|cat)", "apple", false},
		{"(dog|cat)", "dog", true},
		{"(dog|cat)", "cat", true},
		{"^I see (\\d (cat|dog|cow)s?(, | and )?)+$", "I see 1 cat, 2 dogs and 3 cows", true},
		{"[^xyz]+,123", "efg,123", true},
		{"([^xyz]+),123", "efg,123", true},
	}
	checkCases(t, tests)
}

func TestMatchSingleBackreference(t *testing.T) {
	tests := []testCase{
		{"(cat) and \\1", "cat and dog", false},
		{"(cat) and \\1", "cat and cat", true},
	}
	checkCases(t, tests)
}

func TestMatchMultipleBackreferences(t *testing.T) {
	tests := []testCase{
		{"(\\d+) (\\w+) squares and \\1 \\2 circles", "3 red squares and 4 red circles", false},
		{"(\\d+) (\\w+) squares and \\1 \\2 circles", "3 red squares and 3 red circles", true},
	}
	checkCases(t, tests)
}

func TestNestedBackreferences(t *testing.T) {
	tests := []testCase{
		{"('(cat) and \\2') is the same as \\1", "'cat and cat' is the same as 'cat and cat'", true},
		{"('(cat) and \\2') is the same as \\1", "'cat and dog' is the same as 'cat and dog'", false},
		{"(([abc]+)-([def]+)) is \\1, not ([^xyz]+), \\2, or \\3", "abc-def is abc-def, not efg, abc, or def", true},
	}
	checkCases(t, tests)
}
