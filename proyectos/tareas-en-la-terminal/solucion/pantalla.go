package main

import (
	"fmt"
	"strings"

	"charm.land/bubbletea/v2"
)

// Pantalla es la lista a pantalla completa. El cursor dice qué tarea está elegida.
type Pantalla struct {
	Lista  Lista
	Cursor int
}

func (p Pantalla) Init() tea.Cmd { return nil }

// Update recibe cada tecla: arriba y abajo mueven, espacio marca, x borra y q sale.
func (p Pantalla) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	tecla, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return p, nil
	}
	ultima := len(p.Lista.Tareas) - 1
	switch tecla.String() {
	case "q", "ctrl+c":
		return p, tea.Quit
	case "up":
		p.Cursor = max(p.Cursor-1, 0)
	case "down":
		p.Cursor = max(min(p.Cursor+1, ultima), 0)
	case "space":
		if ultima >= 0 {
			p.Lista.Marcar(p.Lista.Tareas[p.Cursor].ID)
		}
	case "x":
		if ultima >= 0 {
			p.Lista.Borrar(p.Lista.Tareas[p.Cursor].ID)
			p.Cursor = max(min(p.Cursor, ultima-1), 0) // si era la última, sube
		}
	}
	return p, nil
}

// View dibuja la pantalla entera. Bubble Tea la llama después de cada tecla.
func (p Pantalla) View() tea.View {
	if len(p.Lista.Tareas) == 0 {
		return tea.NewView("No hay tareas. Pulsa q para salir.\n")
	}
	var b strings.Builder
	hechas := 0
	for i, t := range p.Lista.Tareas {
		cursor, marca := " ", " "
		if i == p.Cursor {
			cursor = ">"
		}
		if t.Hecha {
			marca = "x"
			hechas++
		}
		fmt.Fprintf(&b, "%s [%s] %s\n", cursor, marca, t.Texto)
	}
	fmt.Fprintf(&b, "\n%d de %d hechas\nespacio marca, x borra, q sale\n", hechas, len(p.Lista.Tareas))
	return tea.NewView(b.String())
}
