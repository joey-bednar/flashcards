package main

import (
	"os"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"

	"flashcards/internal/cards"
)

var (
	codeStyle     = styles.Get("monokai")
	codeFormatter = pickFormatter()
	plainCode     = lipgloss.NewStyle() // for code fences with no or unknown language
	langLabel     = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
)

// pickFormatter uses 24-bit color when the terminal advertises it, and
// falls back to the 256-color palette otherwise.
func pickFormatter() chroma.Formatter {
	switch os.Getenv("COLORTERM") {
	case "truecolor", "24bit":
		return formatters.Get("terminal16m")
	}
	return formatters.Get("terminal256")
}

// renderText renders card text for the terminal. Prose is drawn with
// proseStyle; ``` fenced code blocks are syntax highlighted using the
// language named after the opening fence (e.g. ```python). The fence
// lines are replaced by a small label naming the language.
func renderText(text string, proseStyle lipgloss.Style) string {
	var out []string
	for _, seg := range cards.Split(text) {
		if !seg.Code {
			out = append(out, proseStyle.Render(seg.Text))
			continue
		}
		if seg.Lang != "" {
			out = append(out, langLabel.Render(seg.Lang))
		}
		out = append(out, highlight(seg.Text, seg.Lang))
	}
	return strings.Join(out, "\n")
}

// highlight returns code with ANSI color codes for the given language.
// Unknown or missing languages are returned without highlighting.
func highlight(code, lang string) string {
	lexer := cards.Lexer(lang)
	if lexer == nil {
		return plainCode.Render(code)
	}
	it, err := chroma.Coalesce(lexer).Tokenise(nil, code)
	if err != nil {
		return plainCode.Render(code)
	}
	var sb strings.Builder
	if err := codeFormatter.Format(&sb, codeStyle, it); err != nil {
		return plainCode.Render(code)
	}
	return strings.TrimRight(sb.String(), "\n")
}
