package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestSelectedRecipeSupportsFriendlyPositionalSyntax(t *testing.T) {
	r, remaining, err := selectedRecipe([]string{"inkling", "--yes", "--workers", "2"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "inkling-2-mini-cyber" {
		t.Fatalf("selected %q", r.Name)
	}
	if len(remaining) != 3 || remaining[0] != "--yes" {
		t.Fatalf("unexpected remaining arguments: %#v", remaining)
	}
}

func TestSelectedRecipeUsesRecommendedInklingDefault(t *testing.T) {
	r, remaining, err := selectedRecipe([]string{"--yes"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "inkling-2-mini-cyber" || len(remaining) != 1 {
		t.Fatalf("recipe=%q remaining=%#v", r.Name, remaining)
	}
}

func TestSelectedRecipeSupportsExplicitFlag(t *testing.T) {
	r, remaining, err := selectedRecipe([]string{"--yes", "--recipe=inkling"})
	if err != nil {
		t.Fatal(err)
	}
	if r.Name != "inkling-2-mini-cyber" || len(remaining) != 1 || remaining[0] != "--yes" {
		t.Fatalf("recipe=%q remaining=%#v", r.Name, remaining)
	}
}

func TestConfirmSetupRequiresExplicitYes(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{input: "y\n", want: true},
		{input: "YES\n", want: true},
		{input: "\n", want: false},
		{input: "n\n", want: false},
		{input: "", want: false},
	}
	for _, test := range tests {
		var output bytes.Buffer
		got, err := confirmSetup(strings.NewReader(test.input), &output)
		if err != nil {
			t.Fatal(err)
		}
		if got != test.want {
			t.Errorf("input %q: got %t, want %t", test.input, got, test.want)
		}
		if !strings.Contains(output.String(), "[y/N]") {
			t.Errorf("input %q: prompt missing from %q", test.input, output.String())
		}
	}
}
