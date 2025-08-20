package grepfile_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/codecrafters-io/grep-starter-go/app/grepfile"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSingleFile(t *testing.T) {
	testCases := []struct {
		pattern       string
		content       string
		isMatching    bool
		matchingLines []string
	}{
		{"carrot", "apple", false, []string{}},
		{"appl.*", "apple", true, []string{"apple"}},
	}

	tempDir := t.TempDir()

	for _, tt := range testCases {
		t.Run(tt.pattern+"_"+tt.content, func(t *testing.T) {
			tempFilePath := filepath.Join(tempDir, "input.txt")
			err := os.WriteFile(tempFilePath, []byte(tt.content), fs.ModePerm)
			require.NoError(t, err)

			isMatching, matchingLines, err := grepfile.GrepFile(tempFilePath, tt.pattern)
			require.NoError(t, err)
			assert.Equal(t, tt.isMatching, isMatching)
			assert.Equal(t, tt.matchingLines, matchingLines)
		})
	}

}
