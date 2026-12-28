package main

import (
	"strings"
	"testing"
)

func TestRenderHTMLEscapesProseAndHighlightsCode(t *testing.T) {
	out, err := renderHTML("Is <b> & safe?\n```cpp\nint x = 1 < 2;\n```")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<b>") {
		t.Errorf("prose was not escaped: %s", out)
	}
	if !strings.Contains(out, "&lt;b&gt; &amp; safe?") {
		t.Errorf("escaped prose missing: %s", out)
	}
	if !strings.Contains(out, `<div class="lang">cpp</div>`) {
		t.Errorf("language label missing: %s", out)
	}
	if !strings.Contains(out, `class="chroma"`) || !strings.Contains(out, "<span") {
		t.Errorf("code was not highlighted: %s", out)
	}
	if strings.Contains(out, "```") {
		t.Errorf("fence lines should be hidden: %s", out)
	}
}

func TestRenderHTMLUnknownLanguageIsEscaped(t *testing.T) {
	out, err := renderHTML("```\n<script>alert(1)</script>\n```")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<script>") {
		t.Errorf("plain code block was not escaped: %s", out)
	}
}

func TestCheckOutRejectsDangerousDirs(t *testing.T) {
	inputs := []string{"web", "decks"}
	for _, out := range []string{".", "..", "web", "decks", "decks/sub", "web/.."} {
		if err := checkOut(out, inputs); err == nil {
			t.Errorf("checkOut(%q) = nil, want error", out)
		}
	}
	for _, out := range []string{"_site", "build/site"} {
		if err := checkOut(out, inputs); err != nil {
			t.Errorf("checkOut(%q) = %v, want nil", out, err)
		}
	}
}
