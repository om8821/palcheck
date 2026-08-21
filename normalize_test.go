package main

import (
	"errors"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"punctuation stripped", "A man, a plan, a canal: Panama", "amanaplanacanalpanama"},
		{"digits kept", "12-21", "1221"},
		{"case folded", "Taco Cat", "tacocat"},
		{"accented letters kept", "Anna!", "anna"},
		{"nothing left", "!!! ---", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Normalize(tc.in); got != tc.want {
				t.Fatalf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestCheckPalindrome(t *testing.T) {
	result, err := Check("A man, a plan, a canal: Panama")
	if err != nil {
		t.Fatalf("Check returned %v", err)
	}
	if !result.Palindrome {
		t.Fatalf("expected a palindrome, got %+v", result)
	}
	if result.Normalized != "amanaplanacanalpanama" {
		t.Fatalf("Normalized = %q", result.Normalized)
	}
	if result.Length != 21 {
		t.Fatalf("Length = %d, want 21", result.Length)
	}
}

func TestCheckNotPalindrome(t *testing.T) {
	result, err := Check("nginx-log")
	if err != nil {
		t.Fatalf("Check returned %v", err)
	}
	if result.Palindrome {
		t.Fatalf("expected a mismatch, got %+v", result)
	}
	if result.Normalized != "nginxlog" || result.Length != 8 {
		t.Fatalf("unexpected result %+v", result)
	}
}

func TestCheckRejectsEmpty(t *testing.T) {
	if _, err := Check("--"); !errors.Is(err, ErrEmptyCandidate) {
		t.Fatalf("err = %v, want ErrEmptyCandidate", err)
	}
}
