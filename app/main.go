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

type inputParameters struct {
	regex       string
	isRecursive bool
}

// Usage: echo <input_text> | your_program.sh -E <pattern>
func main() {
	input := readInputParameters()

	switch {
	case input.isRecursive:
		matchDirectory(input.regex, flag.Arg(0))
	case len(flag.Args()) > 0:
		matchFileContents(input.regex, flag.Args())
	default:
		matchStdin(input.regex)
	}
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

func createMatcher(regex string) func(file string) ([]string, error) {
	return func(file string) ([]string, error) {
		matchingLines, err := grepfile.GrepFile(file, regex)
		if err != nil {
			return nil, err
		}
		return matchingLines, nil
	}
}

func matchFileContents(regex string, files []string) {
	filewalk := filewalk.NewFilewalk(os.Stdout, createMatcher(regex))
	isMatching, err := filewalk.ProcessFiles(files)
	produceExitCode(isMatching, err)
}

func matchDirectory(regex string, dir string) {
	filewalk := filewalk.NewFilewalk(os.Stdout, createMatcher(regex))
	isMatching, err := filewalk.ProcessDirectory(dir)
	produceExitCode(isMatching, err)
}

func produceExitCode(isMatching bool, err error) {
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

func readInputParameters() inputParameters {
	pattern := flag.String("E", "", "RegEx pattern")
	recursive := flag.Bool("r", false, "Recurse into directory")

	flag.Parse()

	if pattern == nil || *pattern == "" {
		fmt.Fprintf(os.Stderr, "Pattern not defined\n")
		os.Exit(2)
	}

	regex := *pattern
	return inputParameters{
		regex:       regex,
		isRecursive: *recursive,
	}
}
