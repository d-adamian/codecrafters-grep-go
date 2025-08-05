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

func TestSingleElement(t *testing.T) {
	tests := []struct{
		regex string
		elementType patterns.ElementType
		value string
	} {
		{"a", patterns.LiteralChar, "a"},
		{"\\d", patterns.DigitSymbol, "\\d"},
		{"\\w", patterns.AlphaNumericChar, "\\w"},
	}

	for _, tt := range tests {
		pattern, err := parser.ParseRegex(tt.regex)
		require.NoError(t, err)
		assert.Equal(t, pattern.Type, tt.elementType)
		assert.Equal(t, pattern.Value, tt.value)
	}
}
