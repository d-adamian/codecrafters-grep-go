package filewalk_test

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

			isMatching, err := filewalk.NewFilewalk(&buf, matcherFn).ProcessFiles([]string{filePath})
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
	isMatching, err := filewalk.NewFilewalk(&buf, matcherFn).ProcessFiles(files)
	require.NoError(t, err)
	assert.Equal(t, true, isMatching)
	assert.Equal(t, "first.txt:line_1_1\nfirst.txt:line_1_3\nthird.txt:line_3_1\n", buf.String())
}

func TestProcessDirectory(t *testing.T) {
	tempDir := t.TempDir()
	dir := filepath.Join(tempDir, "dir")

	require.NoError(t, os.MkdirAll(filepath.Join(dir, "subdir"), fs.ModePerm))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fruits.txt"), []byte("pear\nstrawberry"), fs.ModePerm))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "subdir", "vegetables.txt"), []byte("celery\ncarrot"), fs.ModePerm))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "vegetables.txt"), []byte("cucumber\ncorn"), fs.ModePerm))

	matcherFn := func(path string) ([]string, error) {
		fileContents, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		allLines := strings.Split(string(fileContents), "\n")
		matchingLines := make([]string, 0)
		for _, line := range allLines {
			if strings.Contains(line, "er") {
				matchingLines = append(matchingLines, line)
			}
		}
		fmt.Println("matcherFn: path=", path, ", matchingLines=", matchingLines)
		return matchingLines, nil
	}
	var buf bytes.Buffer

	isMatching, err := filewalk.NewFilewalk(&buf, matcherFn).ProcessDirectory(dir)
	require.NoError(t, err)
	assert.Equal(t, true, isMatching)
	expectedOutput := `dir/fruits.txt:strawberry
dir/subdir/vegetables.txt:celery
dir/vegetables.txt:cucumber
`
	assert.Equal(t, expectedOutput, buf.String())
}
