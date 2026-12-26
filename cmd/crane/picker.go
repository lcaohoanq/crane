package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

type tool struct{ Package, Executable, Source string }
type catalog struct {
	Tools map[string]tool `yaml:"crane_tools"`
	names []string
}

func load(root string) (catalog, error) {
	var db catalog
	b, err := os.ReadFile(filepath.Join(root, "registry/tools.yml"))
	if err != nil {
		return db, err
	}
	if err = yaml.Unmarshal(b, &db); err != nil {
		return db, err
	}
	for name, t := range db.Tools {
		if !profileName.MatchString(name) || t.Package == "" || t.Executable == "" {
			return db, fmt.Errorf("invalid registry entry %q", name)
		}
		if t.Source != "" && t.Source != "repo" && t.Source != "aur" {
			return db, fmt.Errorf("invalid source %q for %q", t.Source, name)
		}
		db.names = append(db.names, name)
	}
	if len(db.names) == 0 {
		return db, fmt.Errorf("empty registry")
	}
	sort.Strings(db.names)
	return db, nil
}
func (t tool) installed() bool { _, err := exec.LookPath(t.Executable); return err == nil }
func selected(c *cobra.Command, root string, names []string, preview bool) error {
	play := filepath.Join(root, ".venv/bin/ansible-playbook")
	if _, err := exec.LookPath(play); err != nil {
		return fmt.Errorf("run crane init first: %w", err)
	}
	data, err := json.Marshal(map[string][]string{"crane_selected": names})
	if err != nil {
		return err
	}
	flag := "--ask-become-pass"
	if preview {
		flag = "--check"
	}
	return run(c, root, play, "-i", "localhost,", "site.yml", "-e", "crane_profile=default", "-e", string(data), flag)
}

type picker struct {
	db             catalog
	checked        map[string]bool
	cursor, height int
	action, query  string
	filtering      bool
}

func (m picker) Init() tea.Cmd { return nil }
func (m picker) choices() []string {
	var names []string
	for _, n := range m.db.names {
		if m.checked[n] {
			names = append(names, n)
		}
	}
	return names
}
func (m picker) matches() []string {
	var found []string
	for _, name := range m.db.names {
		remaining := strings.ToLower(m.query)
		for _, r := range strings.ToLower(name) {
			if strings.HasPrefix(remaining, string(r)) {
				remaining = remaining[len(string(r)):]
			}
		}
		if remaining == "" {
			found = append(found, name)
		}
	}
	return found
}
func (m picker) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = max(1, k.Height-7)
	case tea.KeyMsg:
		names := m.matches()
		if m.filtering && k.Type != tea.KeyCtrlC {
			switch k.Type {
			case tea.KeyEsc:
				m.query = ""
				m.filtering = false
			case tea.KeyEnter:
				m.filtering = false
			case tea.KeyBackspace:
				if m.query != "" {
					r := []rune(m.query)
					m.query = string(r[:len(r)-1])
				}
			case tea.KeyRunes:
				m.query += string(k.Runes)
			}
			m.cursor = 0
			return m, nil
		}
		switch k.String() {
		case "/":
			m.filtering = true
		case "esc":
			if m.query != "" {
				m.query = ""
				m.cursor = 0
				return m, nil
			}
			return m, tea.Quit
		case "q", "ctrl+c":
			return m, tea.Quit
		case "up", "k":
			m.cursor = max(0, m.cursor-1)
		case "down", "j":
			m.cursor = max(0, min(len(names)-1, m.cursor+1))
		case " ":
			if len(names) == 0 {
				return m, nil
			}
			name := names[m.cursor]
			m.checked[name] = !m.checked[name]
		case "enter", "a":
			if len(m.choices()) > 0 {
				m.action = k.String()
				return m, tea.Quit
			}
		}
	}
	return m, nil
}
func (m picker) View() string {
	var b strings.Builder
	names := m.matches()
	accent := lipgloss.NewStyle().Foreground(lipgloss.Color("81")).Bold(true)
	fmt.Fprintf(&b, "%s   %d tools  ·  %d selected\n", accent.Render("CRANE"), len(names), len(m.choices()))
	prompt := m.query
	if m.filtering {
		prompt += "▏"
	}
	fmt.Fprintf(&b, "Filter  %s\n\n", prompt)
	if len(names) == 0 {
		b.WriteString("No matches\n")
	}
	start := max(0, m.cursor-m.height+1)
	for i := start; i < min(start+m.height, len(names)); i++ {
		n := names[i]
		cursor, mark, status := " ", " ", "available"
		if i == m.cursor {
			cursor = accent.Render("›")
		}
		if m.checked[n] {
			mark = accent.Render("✓")
		}
		if m.db.Tools[n].installed() {
			status = lipgloss.NewStyle().Foreground(lipgloss.Color("78")).Render("installed")
		}
		if m.db.Tools[n].Source == "aur" {
			status += " (AUR)"
		}
		fmt.Fprintf(&b, "%s [%s] %-18s %s\n", cursor, mark, n, status)
	}
	if m.filtering {
		return b.String() + "\nEnter finish filter · Esc reset\n"
	}
	return b.String() + "\n/ filter · ↑↓ move · space select · enter preview · a apply · q quit\n"
}
func pickerCommand(root string) *cobra.Command {
	return &cobra.Command{Use: "tui", Short: "Select tools interactively", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		db, err := load(root)
		if err != nil {
			return err
		}
		result, err := tea.NewProgram(picker{db: db, checked: map[string]bool{}, height: 10}, tea.WithAltScreen()).Run()
		if err != nil {
			return err
		}
		m := result.(picker)
		if m.action == "" {
			return nil
		}
		return selected(c, root, m.choices(), m.action == "enter")
	}}
}
