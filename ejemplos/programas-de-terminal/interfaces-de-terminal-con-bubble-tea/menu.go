package main

import (
	"fmt"
	"strings"

	"charm.land/bubbletea/v2"
)

type menu struct {
	cursor   int
	opciones []string
}

func (m menu) Init() tea.Cmd { return nil }

func (m menu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if t, ok := msg.(tea.KeyPressMsg); ok {
		switch t.String() {
		case "up":
			m.cursor = max(m.cursor-1, 0)
		case "down":
			m.cursor = min(m.cursor+1, len(m.opciones)-1)
		case "q":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m menu) View() tea.View {
	var b strings.Builder
	for i, o := range m.opciones {
		marca := "  "
		if i == m.cursor {
			marca = "> "
		}
		b.WriteString(marca + o + "\n")
	}
	return tea.NewView(b.String())
}

func main() {
	var m tea.Model = menu{opciones: []string{"pan", "té", "café"}}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	fmt.Print(m.View().Content)
}
