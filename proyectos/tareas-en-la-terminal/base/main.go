package main

import (
	"fmt"
	"os"
	"path/filepath"

	"charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
)

func main() {
	casa, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	ruta := filepath.Join(casa, "tareas.json")

	raiz := Ordenes(ruta)
	// Sin ninguna orden, abre la pantalla completa
	raiz.RunE = func(*cobra.Command, []string) error {
		l, err := Cargar(ruta)
		if err != nil {
			return err
		}
		fin, err := tea.NewProgram(Pantalla{Lista: l}).Run()
		if err != nil {
			return err
		}
		return Guardar(ruta, fin.(Pantalla).Lista)
	}
	if raiz.Execute() != nil {
		os.Exit(1)
	}
}
