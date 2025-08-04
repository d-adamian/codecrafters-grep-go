package parser_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUnsupportedPattern(t *testing.T) {
	_, err := parser.ParseRegex("????????")
	require.Error(t, err)
}

func TestSingleChar(t *testing.T) {
	pattern, err := parser.ParseRegex("a")
	require.NoError(t, err)
	assert.Equal(t, pattern.Type, patterns.LiteralChar)
	assert.Equal(t, pattern.Value, "a")
}

func TestDigit(t *testing.T) {
	pattern, err := parser.ParseRegex("\\d")
	require.NoError(t, err)
	assert.Equal(t, pattern.Type, patterns.DigitSymbol)
	assert.Equal(t, pattern.Value, "\\d")
}
