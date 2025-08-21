package filewalk

import (
	"bufio"
	"io"
)

func ProcessFiles(files []string, output io.Writer, matcherFn func(string) ([]string, error)) (bool, error) {
	writer := bufio.NewWriter(output)

	isMultiple := len(files) > 1
	isAnyMatching := false
	for _, path := range files {
		matchingLines, err := matcherFn(path)
		if err != nil {
			return false, err
		}

		isAnyMatching = isAnyMatching || len(matchingLines) > 0
		prefix := ""
		if isMultiple {
			prefix = path + ":"
		}
		for _, line := range matchingLines {
			if _, err := writer.WriteString(prefix + line); err != nil {
				return false, err
			}
			if _, err := writer.WriteRune('\n'); err != nil {
				return false, err
			}
		}
	}

	if err := writer.Flush(); err != nil {
		return false, err
	}

	return isAnyMatching, nil
}
