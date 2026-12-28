package main

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	menuTitleStyle  = lipgloss.NewStyle().Bold(true)
	menuCursorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("12")).Bold(true)
	menuErrStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("9"))
)

// deckMenu is the deck picker opened with "-". Changes are made to a
// working copy of the selection and only applied when confirmed.
type deckMenu struct {
	cursor  int
	checked map[string]bool
	err     string
}

func newDeckMenu(decks []string, selected map[string]bool, current string) *deckMenu {
	dm := &deckMenu{checked: make(map[string]bool, len(selected))}
	for d, on := range selected {
		dm.checked[d] = on
	}
	// Start with the cursor on the deck of the card being studied.
	for i, d := range decks {
		if d == current {
			dm.cursor = i
		}
	}
	return dm
}

// updateMenu handles keys while the deck menu is open.
func (m model) updateMenu(key string) (model, tea.Cmd) {
	dm := m.menu
	dm.err = ""
	switch key {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc", "-":
		m.menu = nil // cancel: discard changes
	case "j", "down":
		dm.cursor = (dm.cursor + 1) % len(m.decks)
	case "k", "up":
		dm.cursor = (dm.cursor - 1 + len(m.decks)) % len(m.decks)
	case " ", "x":
		d := m.decks[dm.cursor]
		dm.checked[d] = !dm.checked[d]
	case "a":
		// Select all, or clear all if everything is already selected.
		all := true
		for _, d := range m.decks {
			all = all && dm.checked[d]
		}
		for _, d := range m.decks {
			dm.checked[d] = !all
		}
	case "o":
		// Only the deck under the cursor.
		for _, d := range m.decks {
			dm.checked[d] = false
		}
		dm.checked[m.decks[dm.cursor]] = true
	case "enter":
		if !m.applySelection(dm.checked) {
			dm.err = "Select at least one deck."
			return m, nil
		}
		m.menu = nil
	}
	return m, nil
}

func (m model) menuView() string {
	dm := m.menu
	counts := map[string]int{}
	for _, c := range m.all {
		counts[deckName(c)]++
	}

	var b strings.Builder
	b.WriteString(menuTitleStyle.Render("Choose decks to study"))
	b.WriteString("\n\n")
	for i, d := range m.decks {
		box := "[ ]"
		if dm.checked[d] {
			box = "[x]"
		}
		line := fmt.Sprintf("%s %s %s", box, d, headerStyle.Render(fmt.Sprintf("(%d)", counts[d])))
		if i == dm.cursor {
			line = menuCursorStyle.Render("> ") + line
		} else {
			line = "  " + line
		}
		b.WriteString(line + "\n")
	}
	b.WriteString("\n")
	if dm.err != "" {
		b.WriteString(menuErrStyle.Render(dm.err) + "\n")
	}
	b.WriteString(hintStyle.Render("j/k: move  ·  space: toggle  ·  o: only this  ·  a: all/none  ·  enter: study  ·  esc: cancel"))
	b.WriteString("\n")
	return b.String()
}
