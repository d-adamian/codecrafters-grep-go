package filewalk_test

import (
	"bytes"
	"fmt"
	"strconv"
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/filewalk"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestProcessSingleFile(t *testing.T) {
	testCases := []struct {
		isMatching bool
		output     string
	}{
		{true, "matched_line\n"},
		{false, ""},
	}

	for _, tt := range testCases {
		t.Run("isMatching="+strconv.FormatBool(tt.isMatching), func(t *testing.T) {
			filePath := "test_file.txt"
			matcherFn := func(path string) ([]string, error) {
				if path == filePath {
					if tt.isMatching {
						return []string{"matched_line"}, nil
					} else {
						return []string{}, nil
					}
				} else {
					return nil, fmt.Errorf("unexpected file: %s", path)
				}
			}

			var buf bytes.Buffer

			isMatching, err := filewalk.ProcessFiles([]string{filePath}, &buf, matcherFn)
			require.NoError(t, err)
			assert.Equal(t, tt.isMatching, isMatching)
			assert.Equal(t, tt.output, buf.String())
		})
	}
}

func TestProcessMultipleFiles(t *testing.T) {

	firstFile := "first.txt"
	secondFile := "second.txt"
	thirdFile := "third.txt"

	matchingLines := make(map[string][]string)
	matchingLines[firstFile] = []string{"line_1_1", "line_1_3"}
	matchingLines[thirdFile] = []string{"line_3_1"}

	matcherFn := func(path string) ([]string, error) {
		return matchingLines[path], nil
	}
	var buf bytes.Buffer

	files := []string{firstFile, secondFile, thirdFile}
	isMatching, err := filewalk.ProcessFiles(files, &buf, matcherFn)
	require.NoError(t, err)
	assert.Equal(t, true, isMatching)
	assert.Equal(t, "first.txt:line_1_1\nfirst.txt:line_1_3\nthird.txt:line_3_1\n", buf.String())
}
