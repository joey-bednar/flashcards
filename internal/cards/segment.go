package cards

import (
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

// Segment is a run of card text: either prose or the body of a ``` fenced
// code block.
type Segment struct {
	Code bool
	Lang string // language named after the opening fence, if any
	Text string
}

// Split breaks card text into prose and code segments. The fence lines
// themselves are dropped. An unclosed fence runs to the end of the text.
func Split(text string) []Segment {
	var (
		segs    []Segment
		buf     []string
		inFence bool
		lang    string
	)
	flush := func() {
		if len(buf) > 0 {
			segs = append(segs, Segment{Code: inFence, Lang: lang, Text: strings.Join(buf, "\n")})
			buf = buf[:0]
		}
	}
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") {
			flush()
			if inFence {
				lang = ""
			} else {
				lang = strings.TrimSpace(strings.TrimPrefix(trimmed, "```"))
			}
			inFence = !inFence
			continue
		}
		buf = append(buf, line)
	}
	flush()
	return segs
}

// Lexer maps a fence language tag to a chroma lexer, or nil if the tag is
// empty or unknown. Chroma already knows most aliases (py, golang, rs, c++,
// js, ts, sh, ...); a few common extras are added here.
func Lexer(lang string) chroma.Lexer {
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
