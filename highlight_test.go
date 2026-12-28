package main

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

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
