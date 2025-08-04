package matcher

import (
	"bytes"

	"github.com/codecrafters-io/grep-starter-go/app/parser"
	"github.com/codecrafters-io/grep-starter-go/app/patterns"
)

func MatchLine(line []byte, regex string) (bool, error) {
	pattern, err := parser.ParseRegex(regex)
	if err != nil {
		return false, err
	}

	return MatchPattern(line, pattern)
}

func MatchPattern(line []byte, p *patterns.Pattern) (bool, error){
	ok := bytes.ContainsAny(line, p.Value)
	return ok, nil
}