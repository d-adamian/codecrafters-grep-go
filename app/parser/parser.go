package parser

import (
	"fmt"
	"unicode/utf8"

	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

func ParseRegex(regex string) (*patterns.Pattern, error) {
	if regex == "\\d" {
		pattern := patterns.Pattern{
			Type: patterns.DigitSymbol,
			Value: regex,
		}
		return &pattern, nil
	}
	if regex == "\\w" {
		pattern := patterns.Pattern{
			Type: patterns.AlphaNumericChar, 
			Value: regex,
		}
		return &pattern, nil
	}
	if utf8.RuneCountInString(regex) > 1 {
		return nil, fmt.Errorf("unsupported pattern: %q", regex)
	}
	r, _ := utf8.DecodeRuneInString(regex)
	pattern := patterns.Pattern{
		Type: patterns.LiteralChar,
		Value: string([]rune{r}),
	}
	return &pattern, nil
}