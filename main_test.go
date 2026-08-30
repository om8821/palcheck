package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func runCLI(args []string, stdin string) (int, string, string) {
	var out, errOut bytes.Buffer
	code := run(args, strings.NewReader(stdin), &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestRunTextVerdicts(t *testing.T) {
	code, out, _ := runCLI([]string{"A man, a plan, a canal: Panama", "nginx-log"}, "")
	if code != exitMismatch {
		t.Fatalf("exit = %d, want %d", code, exitMismatch)
	}
	want := "palindrome A man, a plan, a canal: Panama\nnot palindrome nginx-log\n"
	if out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}
}

func TestRunAllPalindromesExitsZero(t *testing.T) {
	code, _, errOut := runCLI([]string{"racecar", "Taco cat"}, "")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d (stderr %q)", code, exitOK, errOut)
	}
}

func TestRunJSONOutput(t *testing.T) {
	code, out, _ := runCLI([]string{"-json", "No 'x' in Nixon"}, "")
	if code != exitOK {
		t.Fatalf("exit = %d, want %d", code, exitOK)
	}
	var got Result
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &got); err != nil {
		t.Fatalf("decode %q: %v", out, err)
	}
	if got.Normalized != "noxinnixon" || !got.Palindrome || got.Length != 10 {
		t.Fatalf("unexpected result %+v", got)
	}
}

func TestRunQuietSuppressesOutput(t *testing.T) {
	code, out, _ := runCLI([]string{"-quiet", "nginx-log"}, "")
	if code != exitMismatch {
		t.Fatalf("exit = %d, want %d", code, exitMismatch)
	}
	if out != "" {
		t.Fatalf("stdout = %q, want empty", out)
	}
}

func TestRunReadsCandidatesFromStdin(t *testing.T) {
	code, out, _ := runCLI(nil, "racecar\n\nnginx-log\n")
	if code != exitMismatch {
		t.Fatalf("exit = %d, want %d", code, exitMismatch)
	}
	if lines := strings.Count(out, "\n"); lines != 2 {
		t.Fatalf("printed %d lines, want 2 (%q)", lines, out)
	}
}

func TestRunRejectsEmptyCandidate(t *testing.T) {
	code, _, errOut := runCLI([]string{"..."}, "")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
	if !strings.Contains(errOut, "no letters or digits") {
		t.Fatalf("stderr = %q, want a note about letters and digits", errOut)
	}
}

func TestRunEmptyStdinIsUsageError(t *testing.T) {
	code, _, _ := runCLI(nil, "\n\n")
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}
