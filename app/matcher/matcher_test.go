package matcher_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/matcher"
	"github.com/stretchr/testify/assert"
)

func TestUnsupportedPattern(t *testing.T) {
	_, err := matcher.MatchLine([]byte(""), "???????")
	assert.Error(t, err)
}

func TestMatchSingleChar(t *testing.T) {
	tests := []struct{
		pattern string
		line string
		isMatched bool
	} {
		{"a", "abc", true},
		{"a", "bcd", false},
	}

	for _, tt := range tests {
		isMatched, err := matcher.MatchLine([]byte(tt.line), tt.pattern)
		assert.NoError(t, err)
		assert.Equal(t, tt.isMatched, isMatched)
	}
}