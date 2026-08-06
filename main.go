package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	fs := flag.NewFlagSet("palcheck", flag.ContinueOnError)
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	status := 0
	for _, candidate := range fs.Args() {
		result, err := Check(candidate)
		if err != nil {
			fmt.Fprintf(os.Stderr, "palcheck: %v: %q\n", err, candidate)
			os.Exit(2)
		}
		if !result.Palindrome {
			status = 1
		}
		word := "not palindrome"
		if result.Palindrome {
			word = "palindrome"
		}
		fmt.Printf("%s %s\n", word, result.Input)
	}
	os.Exit(status)
}
