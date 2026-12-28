package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	headerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("8"))
	questionStyle = lipgloss.NewStyle().Bold(true)
	answerStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
	hintStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("8")).Italic(true)
	cardStyle     = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("12")).
			Padding(1, 2)
)

type model struct {
	all      []Card          // every loaded card, in file order
	decks    []string        // sorted deck names
	selected map[string]bool // decks currently being studied
	shuffle  bool

	cards    []Card // cards from the selected decks, in study order
	idx      int
	revealed bool
	width    int

	menu *deckMenu // non-nil while the deck menu is open
}

// deckName is the name a card's deck is shown under: its file path
// relative to the loaded directory, without the .md extension.
func deckName(c Card) string {
	return strings.TrimSuffix(c.Source, ".md")
}

func newModel(all []Card, shuffle bool) model {
	m := model{all: all, shuffle: shuffle, selected: map[string]bool{}}
	for _, c := range all {
		d := deckName(c)
		if !m.selected[d] {
			m.selected[d] = true
			m.decks = append(m.decks, d)
		}
	}
	slices.Sort(m.decks)
	m.applySelection(m.selected)
	return m
}

// applySelection makes the given decks the ones being studied and starts
// again from the first card. It returns false, changing nothing, if the
// selection has no cards.
func (m *model) applySelection(selected map[string]bool) bool {
	var cards []Card
	for _, c := range m.all {
		if selected[deckName(c)] {
			cards = append(cards, c)
		}
	}
	if len(cards) == 0 {
		return false
	}
	if m.shuffle {
		shuffleCards(cards)
	}
	m.selected = selected
	m.cards, m.idx, m.revealed = cards, 0, false
	return true
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
	case tea.KeyMsg:
		if m.menu != nil {
			return m.updateMenu(msg.String())
		}
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			return m, tea.Quit
		case " ", "enter":
			if !m.revealed {
				m.revealed = true
			} else {
				m = m.move(1)
			}
		case "n":
			m = m.move(1)
		case "p":
			m = m.move(-1)
		case "s":
			shuffleCards(m.cards)
			m.idx, m.revealed = 0, false
		case "-":
			m.menu = newDeckMenu(m.decks, m.selected, deckName(m.cards[m.idx]))
		}
	}
	return m, nil
}

func (m model) move(delta int) model {
	n := len(m.cards)
	m.idx = (m.idx + delta + n) % n
	m.revealed = false
	return m
}

func (m model) View() string {
	if m.menu != nil {
		return m.menuView()
	}

	c := m.cards[m.idx]
	var b strings.Builder

	header := fmt.Sprintf("Card %d/%d  ·  %s", m.idx+1, len(m.cards), deckName(c))
	if n := m.selectedCount(); n < len(m.decks) {
		header += fmt.Sprintf("  ·  %d of %d decks", n, len(m.decks))
	}
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	body := renderText(c.Question, questionStyle)
	if m.revealed {
		body += "\n\n" + renderText(c.Answer, answerStyle)
	}
	style := cardStyle
	if m.width > 4 {
		style = style.Width(min(m.width-2, 100))
	}
	b.WriteString(style.Render(body))
	b.WriteString("\n")

	hint := "space: show answer"
	if m.revealed {
		hint = "space: next card"
	}
	b.WriteString(hintStyle.Render(hint + "  ·  n/p: next/prev  ·  s: shuffle  ·  -: decks  ·  q: quit"))
	b.WriteString("\n")
	return b.String()
}

func (m model) selectedCount() int {
	n := 0
	for _, d := range m.decks {
		if m.selected[d] {
			n++
		}
	}
	return n
}

func shuffleCards(cards []Card) {
	rand.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}

func main() {
	noShuffle := flag.Bool("no-shuffle", false, "show cards in file order instead of shuffled")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [file-or-dir ...]\n\n", os.Args[0])
		fmt.Fprintln(os.Stderr, "Quizzes you on Q:/A: cards from .md files (default: ./decks).")
		fmt.Fprintln(os.Stderr)
		flag.PrintDefaults()
	}
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"decks"}
	}

	cards, err := LoadCards(paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	if len(cards) == 0 {
		fmt.Fprintln(os.Stderr, "no cards found in", strings.Join(paths, ", "))
		os.Exit(1)
	}

	if _, err := tea.NewProgram(newModel(cards, !*noShuffle), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}
