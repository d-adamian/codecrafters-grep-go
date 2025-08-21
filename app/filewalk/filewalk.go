package filewalk

import (
	"bufio"
	"io"
	"io/fs"
	"path/filepath"
)

type MatcherFn func(string) ([]string, error)

type Filewalk struct {
	writer        *bufio.Writer
	matcherFn     MatcherFn
	isAnyMatching bool
}

func NewFilewalk(output io.Writer, matcherFn MatcherFn) *Filewalk {
	writer := bufio.NewWriter(output)
	return &Filewalk{
		writer:        writer,
		matcherFn:     matcherFn,
		isAnyMatching: false,
	}
}

func (f *Filewalk) ProcessFiles(files []string) (bool, error) {
	isMultiple := len(files) > 1
	for _, path := range files {
		prefix := ""
		if isMultiple {
			prefix = path + ":"
		}

		isMatching, err := f.processPath(path, prefix)
		if err != nil {
			return false, err
		}

		f.isAnyMatching = f.isAnyMatching || isMatching
	}

	return f.flushAndReturn()
}

func (f *Filewalk) ProcessDirectory(dir string) (bool, error) {
	err := filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			return err
		}
		prefix := filepath.Join(filepath.Base(dir), relPath) + ":"
		isMatching, err := f.processPath(path, prefix)
		if err != nil {
			return err
		}
		f.isAnyMatching = f.isAnyMatching || isMatching
		return nil
	})

	if err != nil {
		return false, err
	}

	return f.flushAndReturn()
}

func (f *Filewalk) flushAndReturn() (bool, error) {
	return f.isAnyMatching, f.writer.Flush()
}

func (f *Filewalk) processPath(path string, prefix string) (bool, error) {
	matchingLines, err := f.matcherFn(path)
	if err != nil {
		return false, err
	}

	for _, line := range matchingLines {
		if _, err := f.writer.WriteString(prefix + line); err != nil {
			return false, err
		}
		if _, err := f.writer.WriteRune('\n'); err != nil {
			return false, err
		}
	}

	isMatching := len(matchingLines) > 0
	return isMatching, nil
}
