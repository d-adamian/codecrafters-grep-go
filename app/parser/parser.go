package parser

import (
	"fmt"
	"unicode/utf8"

	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

func ParseRegex(regex string) (*patterns.Pattern, error) {
	if (utf8.RuneCountInString(regex) > 1) {
		return nil, fmt.Errorf("unsupported pattern: %q", regex)
	}
	r, _ := utf8.DecodeRuneInString(regex)
	pattern := patterns.Pattern{
		Type: patterns.SingleChar,
		Value: string([]rune{r}),
	}
	return &pattern, nil
}