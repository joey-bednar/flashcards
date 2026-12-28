package cards

import (
	"bufio"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Card is a single question/answer flashcard.
type Card struct {
	Question string
	Answer   string
	Source   string // file the card came from, relative to the root it was loaded from
}

// Deck is the name of the deck a card belongs to: its file path relative
// to the loaded directory, without the .md extension.
func (c Card) Deck() string {
	return strings.TrimSuffix(c.Source, ".md")
}

// Parse reads cards from r. The format is:
//
//	Q: question text
//	A: answer text,
//	which may span multiple lines
//
// A card's answer runs until the next "Q:" line. Lines inside ``` code
// fences are never treated as Q:/A: markers. Text before the first "Q:"
// (such as a "# Title" heading) is ignored.
func Parse(r io.Reader, source string) ([]Card, error) {
	var (
		cards   []Card
		cur     *Card
		inAns   bool
		inFence bool
		lineNo  int
		qLine   int
	)

	finish := func() error {
		if cur == nil {
			return nil
		}
		cur.Question = strings.TrimSpace(cur.Question)
		cur.Answer = strings.TrimSpace(cur.Answer)
		if cur.Answer == "" {
			return fmt.Errorf("%s:%d: question has no answer", source, qLine)
		}
		cards = append(cards, *cur)
		cur = nil
		return nil
	}

	sc := bufio.NewScanner(r)
	for sc.Scan() {
		lineNo++
		line := sc.Text()
		trimmed := strings.TrimSpace(line)

		if !inFence {
			switch {
			case strings.HasPrefix(trimmed, "Q:"):
				if err := finish(); err != nil {
					return nil, err
				}
				cur = &Card{Question: strings.TrimSpace(trimmed[2:]), Source: source}
				inAns = false
				qLine = lineNo
				continue
			case strings.HasPrefix(trimmed, "A:") && cur != nil && !inAns:
				cur.Answer = strings.TrimSpace(trimmed[2:])
				inAns = true
				continue
			}
		}

		if strings.HasPrefix(trimmed, "```") {
			inFence = !inFence
		}

		if cur == nil {
			continue
		}
		if inAns {
			cur.Answer += "\n" + line
		} else {
			cur.Question += "\n" + line
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if err := finish(); err != nil {
		return nil, err
	}
	return cards, nil
}

// Load loads cards from each path. A path may be a single file or a
// directory, which is searched recursively for .md files.
func Load(paths []string) ([]Card, error) {
	var cards []Card
	for _, root := range paths {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			c, err := loadFile(root, filepath.Base(root))
			if err != nil {
				return nil, err
			}
			cards = append(cards, c...)
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || filepath.Ext(path) != ".md" {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				rel = path
			}
			c, err := loadFile(path, rel)
			if err != nil {
				return err
			}
			cards = append(cards, c...)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return cards, nil
}

func loadFile(path, source string) ([]Card, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f, source)
}
