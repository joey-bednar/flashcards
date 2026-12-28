package main

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"flashcards/internal/cards"
)

func press(t *testing.T, m model, keys ...string) model {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case " ":
			msg = tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(model)
	}
	return m
}

func testModel() model {
	return newModel([]cards.Card{
		{Question: "a1", Answer: "x", Source: "a.md"},
		{Question: "b1", Answer: "x", Source: "b/b.md"},
		{Question: "a2", Answer: "x", Source: "a.md"},
		{Question: "c1", Answer: "x", Source: "c.md"},
	}, false)
}

func questions(m model) []string {
	var qs []string
	for _, c := range m.cards {
		qs = append(qs, c.Question)
	}
	return qs
}

func TestDeckMenuOnlyThisDeck(t *testing.T) {
	m := testModel()
	if len(m.cards) != 4 || len(m.decks) != 3 {
		t.Fatalf("got %d cards, %d decks", len(m.cards), len(m.decks))
	}
	// Cursor starts on the current card's deck ("a"); "o" selects only it.
	m = press(t, m, "-", "o", "enter")
	if m.menu != nil {
		t.Fatal("menu should be closed after enter")
	}
	if got := questions(m); len(got) != 2 || got[0] != "a1" || got[1] != "a2" {
		t.Errorf("cards = %v, want [a1 a2]", got)
	}
}

func TestDeckMenuToggle(t *testing.T) {
	m := testModel()
	// Deselect "a" (cursor start), move down to "b/b", deselect it too.
	m = press(t, m, "-", " ", "j", " ", "enter")
	if got := questions(m); len(got) != 1 || got[0] != "c1" {
		t.Errorf("cards = %v, want [c1]", got)
	}
}

func TestDeckMenuEmptySelectionRejected(t *testing.T) {
	m := testModel()
	m = press(t, m, "-", "a", "enter") // "a" clears all
	if m.menu == nil || m.menu.err == "" {
		t.Fatal("expected menu to stay open with an error")
	}
	if len(m.cards) != 4 {
		t.Errorf("cards changed to %d, want 4", len(m.cards))
	}
}

func TestDeckMenuCancelKeepsSelection(t *testing.T) {
	m := testModel()
	m = press(t, m, "-", "o", "esc")
	if m.menu != nil || len(m.cards) != 4 {
		t.Errorf("cancel should discard changes: menu=%v cards=%d", m.menu, len(m.cards))
	}
}
