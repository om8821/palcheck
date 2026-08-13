package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// Exit statuses returned by run and forwarded by main.
const (
	exitOK       = 0
	exitMismatch = 1
	exitUsage    = 2
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run parses flags, collects candidates, and prints one verdict per candidate.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	fs.SetOutput(stderr)
	asJSON := fs.Bool("json", false, "print one JSON object per candidate")
	quiet := fs.Bool("quiet", false, "print nothing and rely on the exit status")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: palcheck [-json] [-quiet] [candidate ...]")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return exitUsage
	}

	candidates, err := collect(fs.Args(), stdin)
	if err != nil {
		fmt.Fprintf(stderr, "palcheck: %v\n", err)
		return exitUsage
	}

	status := exitOK
	encoder := json.NewEncoder(stdout)
	for _, candidate := range candidates {
		result, err := Check(candidate)
		if err != nil {
			fmt.Fprintf(stderr, "palcheck: %v: %q\n", err, candidate)
			return exitUsage
		}
		if !result.Palindrome {
			status = exitMismatch
		}
		if *quiet {
			continue
		}
		if *asJSON {
			if err := encoder.Encode(result); err != nil {
				fmt.Fprintf(stderr, "palcheck: %v\n", err)
				return exitUsage
			}
			continue
		}
		fmt.Fprintf(stdout, "%s %s\n", verdict(result.Palindrome), result.Input)
	}
	return status
}

// verdict turns the boolean result into the word printed in text mode.
func verdict(palindrome bool) string {
	if palindrome {
		return "palindrome"
	}
	return "not palindrome"
}

// collect returns the command line candidates, or reads them from stdin when
// no arguments were supplied. Blank stdin lines are skipped.
func collect(args []string, stdin io.Reader) ([]string, error) {
	if len(args) > 0 {
		return args, nil
	}
	var candidates []string
	scanner := bufio.NewScanner(stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		candidates = append(candidates, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(candidates) == 0 {
		return nil, errors.New("no candidates given and stdin was empty")
	}
	return candidates, nil
}
