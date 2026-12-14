package main

import (
	"encoding/json"
	"testing"
)

func TestResultJSONFieldNames(t *testing.T) {
	result, err := Check("Taco cat")
	if err != nil {
		t.Fatalf("Check returned %v", err)
	}
	payload, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	want := `{"input":"Taco cat","normalized":"tacocat","palindrome":true,"length":7}`
	if string(payload) != want {
		t.Fatalf("json = %s, want %s", payload, want)
	}
}
