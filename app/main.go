package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/codecrafters-io/grep-starter-go/app/filewalk"
	"github.com/codecrafters-io/grep-starter-go/app/grepfile"
	"github.com/codecrafters-io/grep-starter-go/app/matcher"
)

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	regex := readRegex()

	if len(flag.Args()) > 0 {
		matchFileContents(regex)
	}

	matchStdin(regex)

}

func matchStdin(regex string) {
	line, err := io.ReadAll(os.Stdin) // assume we're only dealing with a single line
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: read input text: %v\n", err)
		os.Exit(2)
	}

	ok, err := matcher.MatchLine(line, regex)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}

	if !ok {
		os.Exit(1)
	} else {
		os.Exit(0)
	}
}

func matchFileContents(regex string) {
	isMatching, err := filewalk.ProcessFiles(flag.Args(), os.Stdout, func(file string) ([]string, error) {
		matchingLines, err := grepfile.GrepFile(file, regex)
		if err != nil {
			return nil, err
		}
		return matchingLines, nil
	})

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(2)
	}
	if isMatching {
		os.Exit(0)
	} else {
		os.Exit(1)
	}
}

func readRegex() string {
	pattern := flag.String("E", "", "RegEx pattern")

	flag.Parse()

	if pattern == nil || *pattern == "" {
		fmt.Fprintf(os.Stderr, "Pattern not defined\n")
		os.Exit(2)
	}

	regex := *pattern
	return regex
}
