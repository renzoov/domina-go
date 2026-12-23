package main

import "charm.land/bubbletea/v2"

// Pantalla es la lista a pantalla completa. El cursor dice qué tarea está elegida.
type Pantalla struct {
	Lista  Lista
	Cursor int
}

func (p Pantalla) Init() tea.Cmd { return nil }

// Update recibe cada tecla: arriba y abajo mueven, espacio marca, x borra y q sale.
func (p Pantalla) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Paso 4: escribe aquí
	return p, nil
}

// View dibuja la pantalla entera. Bubble Tea la llama después de cada tecla.
func (p Pantalla) View() tea.View {
	// Paso 5: escribe aquí
	return tea.NewView("")
}
