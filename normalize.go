package main

import (
	"errors"
	"strings"
	"unicode"
)

// ErrEmptyCandidate reports a candidate that carries no letters or digits.
var ErrEmptyCandidate = errors.New("candidate has no letters or digits")

// Result describes the outcome of checking a single candidate.
type Result struct {
	Input      string `json:"input"`
	Normalized string `json:"normalized"`
	Palindrome bool   `json:"palindrome"`
	Length     int    `json:"length"`
}

// Normalize keeps only letters and digits and folds them to lower case.
func Normalize(candidate string) string {
	var b strings.Builder
	b.Grow(len(candidate))
	for _, r := range candidate {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// Check normalizes the candidate and compares it against its own reverse.
func Check(candidate string) (Result, error) {
	normalized := Normalize(candidate)
	if normalized == "" {
		return Result{Input: candidate}, ErrEmptyCandidate
	}
	return Result{
		Input:      candidate,
		Normalized: normalized,
		Palindrome: isMirrored(normalized),
		Length:     len([]rune(normalized)),
	}, nil
}

// isMirrored walks the runes inward and reports whether both halves match.
func isMirrored(s string) bool {
	runes := []rune(s)
	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		if runes[i] != runes[j] {
			return false
		}
	}
	return true
}
