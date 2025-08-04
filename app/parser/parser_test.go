package parser_test

import (
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
	"github.com/stretchr/testify/assert"
)

func TestUnsupportedPattern(t *testing.T) {
	_, err := parser.ParseRegex("????????")
	assert.Error(t, err)
}

func TestSingleChar(t *testing.T) {
	pattern, err := parser.ParseRegex("a")
	assert.NoError(t, err)
	assert.Equal(t, pattern.Type, patterns.SingleChar)
}
