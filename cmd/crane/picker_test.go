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
