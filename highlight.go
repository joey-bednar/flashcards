package main

import (
	"os"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/lipgloss"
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

// renderText renders card text for display. Prose is drawn with
// proseStyle; ``` fenced code blocks are syntax highlighted using the
// language named after the opening fence (e.g. ```python). The fence
// lines are replaced by a small label naming the language.
func renderText(text string, proseStyle lipgloss.Style) string {
	var (
		out     []string
		buf     []string
		inFence bool
		lang    string
	)

	flush := func() {
		if len(buf) == 0 {
			return
		}
		chunk := strings.Join(buf, "\n")
		if inFence {
			if lang != "" {
				out = append(out, langLabel.Render(lang))
			}
			out = append(out, highlight(chunk, lang))
		} else {
			out = append(out, proseStyle.Render(chunk))
		}
		buf = buf[:0]
	}

	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			flush()
			if !inFence {
				lang = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			}
			inFence = !inFence
			continue
		}
		buf = append(buf, line)
	}
	flush() // an unclosed fence is still rendered as code

	return strings.Join(out, "\n")
}

// highlight returns code with ANSI color codes for the given language.
// Unknown or missing languages are returned without highlighting.
func highlight(code, lang string) string {
	lexer := lexerFor(lang)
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

// lexerFor maps a fence language tag to a chroma lexer. Chroma already
// knows most aliases (py, golang, rs, c++, js, ts, sh, ...); a few common
// extras are added here.
func lexerFor(lang string) chroma.Lexer {
	lang = strings.ToLower(lang)
	switch lang {
	case "":
		return nil
	case "zsh", "shell", "console":
		lang = "bash"
	case "cc", "cxx", "hpp", "h++":
		lang = "cpp"
	case "h":
		lang = "c"
	}
	return lexers.Get(lang)
}
