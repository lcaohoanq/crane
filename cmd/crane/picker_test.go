package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"testing"
)

func TestPicker(t *testing.T) {
	m := picker{db: catalog{names: []string{"a", "b"}}, checked: map[string]bool{}}
	key := func(k tea.KeyType) { v, _ := m.Update(tea.KeyMsg{Type: k}); m = v.(picker) }
	key(tea.KeyEnter)
	if m.action != "" {
		t.Fatal("empty action")
	}
	key(tea.KeyDown)
	key(tea.KeySpace)
	key(tea.KeyEnter)
	if m.action != "enter" || len(m.choices()) != 1 || m.choices()[0] != "b" {
		t.Fatal(m)
	}
}

func TestFilter(t *testing.T) {
	m := picker{db: catalog{names: []string{"fzf", "lazygit"}}, checked: map[string]bool{"fzf": true}}
	press := func(k tea.KeyMsg) { next, _ := m.Update(k); m = next.(picker) }
	for _, s := range []string{"/", "LGT"} {
		press(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)})
	}
	press(tea.KeyMsg{Type: tea.KeyEnter})
	press(tea.KeyMsg{Type: tea.KeySpace})
	if len(m.matches()) != 1 || len(m.choices()) != 2 {
		t.Fatal(m)
	}
	press(tea.KeyMsg{Type: tea.KeyEsc})
	if len(m.matches()) != 2 {
		t.Fatal(m)
	}
}
