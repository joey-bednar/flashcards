package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestLexerForRequiredLanguages(t *testing.T) {
	tags := []string{
		"python", "py",
		"go", "golang",
		"rust", "rs",
		"cpp", "c++", "cc", "hpp",
		"c", "h",
		"javascript", "js",
		"typescript", "ts",
		"bash", "sh", "zsh", "shell",
	}
	for _, tag := range tags {
		if lexerFor(tag) == nil {
			t.Errorf("no lexer for %q", tag)
		}
	}
	if lexerFor("") != nil {
		t.Error("empty tag should not highlight")
	}
}

func TestRenderTextStripsFencesAndHighlights(t *testing.T) {
	out := renderText("Intro\n```go\nfunc main() {}\n```\nOutro", lipgloss.NewStyle())
	if strings.Contains(out, "```") {
		t.Errorf("fence lines should be hidden: %q", out)
	}
	if !strings.Contains(out, "\x1b[") {
		t.Errorf("expected ANSI color codes in output: %q", out)
	}
	for _, want := range []string{"Intro", "func", "main", "Outro"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q: %q", want, out)
		}
	}
}
