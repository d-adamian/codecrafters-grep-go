package grepfile

import (
	"bufio"
	"os"

	"github.com/codecrafters-io/grep-starter-go/app/matcher"
)

func GrepFile(path string, regex string) (bool, []string, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	matchingLines := make([]string, 0)
	for scanner.Scan() {
		line := scanner.Text()
		matcher, err := matcher.NewMatcher([]byte(line), regex)
		if err != nil {
			return false, nil, err
		}
		isMatching, err := matcher.MatchPattern()
		if err != nil {
			return false, nil, err
		}

		if isMatching {
			matchingLines = append(matchingLines, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return false, nil, err
	}

	isMatching := len(matchingLines) > 0

	return isMatching, matchingLines, nil

}
