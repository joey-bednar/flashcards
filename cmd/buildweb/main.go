// Command buildweb builds the browser version of the flashcards app as a
// static site (for GitHub Pages or any static host).
//
// It copies the app's HTML/CSS/JS from the web directory and writes:
//
//	cards.js   every card, with questions and answers rendered to HTML
//	chroma.css syntax-highlighting colors (same Monokai theme as the TUI)
//
// Usage:
//
//	go run ./cmd/buildweb [-out _site] [-web web] [deck-dir-or-file ...]
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/alecthomas/chroma/v2"
	chromahtml "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/styles"

	"flashcards/internal/cards"
)

var (
	codeStyle     = styles.Get("monokai")
	codeFormatter = chromahtml.New(chromahtml.WithClasses(true), chromahtml.TabWidth(4))
)

// webCard is a card as the browser app sees it.
type webCard struct {
	Deck     string `json:"deck"`
	Question string `json:"q"` // HTML
	Answer   string `json:"a"` // HTML
}

func main() {
	out := flag.String("out", "_site", "output directory (replaced on each build)")
	webDir := flag.String("web", "web", "directory with the app's static files")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [file-or-dir ...]\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Builds the static web app from .md decks (default: ./decks).")
		fmt.Fprintln(os.Stderr)
		flag.PrintDefaults()
	}
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"decks"}
	}
	if err := build(*out, *webDir, paths); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func build(out, webDir string, paths []string) error {
	all, err := cards.Load(paths)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return fmt.Errorf("no cards found in %s", strings.Join(paths, ", "))
	}

	if err := checkOut(out, append([]string{webDir}, paths...)); err != nil {
		return err
	}
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	if err := copyDir(webDir, out); err != nil {
		return err
	}

	data := struct {
		Cards []webCard `json:"cards"`
		Decks []string  `json:"decks"`
	}{}
	seen := map[string]bool{}
	for _, c := range all {
		q, err := renderHTML(c.Question)
		if err != nil {
			return fmt.Errorf("%s: %w", c.Source, err)
		}
		a, err := renderHTML(c.Answer)
		if err != nil {
			return fmt.Errorf("%s: %w", c.Source, err)
		}
		data.Cards = append(data.Cards, webCard{Deck: c.Deck(), Question: q, Answer: a})
		if !seen[c.Deck()] {
			seen[c.Deck()] = true
			data.Decks = append(data.Decks, c.Deck())
		}
	}
	slices.Sort(data.Decks)

	js, err := json.Marshal(data)
	if err != nil {
		return err
	}
	// A script (not JSON fetched at runtime) so the site also works when
	// index.html is opened straight from disk.
	cardsJS := "window.FLASHCARDS = " + string(js) + ";\n"
	if err := os.WriteFile(filepath.Join(out, "cards.js"), []byte(cardsJS), 0o644); err != nil {
		return err
	}

	css, err := os.Create(filepath.Join(out, "chroma.css"))
	if err != nil {
		return err
	}
	if err := codeFormatter.WriteCSS(css, codeStyle); err != nil {
		css.Close()
		return err
	}
	if err := css.Close(); err != nil {
		return err
	}

	fmt.Printf("built %s: %d cards in %d decks\n", out, len(data.Cards), len(data.Decks))
	return nil
}

// renderHTML renders card text the same way the TUI does: prose as plain
// text (escaped) and ``` code blocks syntax highlighted, each with a small
// label naming its language.
func renderHTML(text string) (string, error) {
	var b strings.Builder
	for _, seg := range cards.Split(text) {
		if !seg.Code {
			if strings.TrimSpace(seg.Text) == "" {
				continue
			}
			b.WriteString(`<div class="prose">`)
			b.WriteString(html.EscapeString(strings.Trim(seg.Text, "\n")))
			b.WriteString("</div>\n")
			continue
		}
		b.WriteString(`<div class="code">`)
		if seg.Lang != "" {
			fmt.Fprintf(&b, `<div class="lang">%s</div>`, html.EscapeString(seg.Lang))
		}
		lexer := cards.Lexer(seg.Lang)
		if lexer == nil {
			fmt.Fprintf(&b, `<pre class="chroma"><code>%s</code></pre>`, html.EscapeString(seg.Text))
		} else {
			it, err := chroma.Coalesce(lexer).Tokenise(nil, seg.Text)
			if err != nil {
				return "", err
			}
			if err := codeFormatter.Format(&b, codeStyle, it); err != nil {
				return "", err
			}
		}
		b.WriteString("</div>\n")
	}
	return b.String(), nil
}

// checkOut refuses output directories that the build's clean step would
// make dangerous to delete: the current directory or any parent of it, or
// a directory that is, contains, or sits inside one of the inputs.
func checkOut(out string, inputs []string) error {
	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	if within(cwd, absOut) {
		return fmt.Errorf("refusing to use %q as output: it would delete the current directory", out)
	}
	for _, in := range inputs {
		absIn, err := filepath.Abs(in)
		if err != nil {
			return err
		}
		if within(absIn, absOut) || within(absOut, absIn) {
			return fmt.Errorf("refusing to use %q as output: it overlaps input %q", out, in)
		}
	}
	return nil
}

// within reports whether path is dir or inside it.
func within(path, dir string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
