package matcher

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

func MatchLine(line []byte, pattern string) (bool, error) {
	if utf8.RuneCountInString(pattern) != 1 {
		return false, fmt.Errorf("unsupported pattern: %q", pattern)
	}

	var ok bool

	ok = bytes.ContainsAny(line, pattern)

	return ok, nil
}
