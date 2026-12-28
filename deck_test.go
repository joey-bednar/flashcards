package main

import (
	"strings"
	"testing"
)

func TestParseCards(t *testing.T) {
	input := "# Title, ignored\n\n" +
		"Q: One?\n" +
		"A: First answer.\n\n" +
		"Q: Two?\n" +
		"A:\n" +
		"```go\n" +
		"Q: not a new card\n" +
		"```\n" +
		"still the answer\n"

	cards, err := ParseCards(strings.NewReader(input), "t.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(cards) != 2 {
		t.Fatalf("got %d cards, want 2", len(cards))
	}
	if cards[0].Question != "One?" || cards[0].Answer != "First answer." {
		t.Errorf("card 0 = %+v", cards[0])
	}
	wantAns := "```go\nQ: not a new card\n```\nstill the answer"
	if cards[1].Question != "Two?" || cards[1].Answer != wantAns {
		t.Errorf("card 1 = %+v", cards[1])
	}
}

func TestParseCardsMissingAnswer(t *testing.T) {
	_, err := ParseCards(strings.NewReader("Q: lonely\n"), "t.md")
	if err == nil || !strings.Contains(err.Error(), "t.md:1") {
		t.Fatalf("want error mentioning t.md:1, got %v", err)
	}
}
