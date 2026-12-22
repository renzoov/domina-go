package main

import (
	"os"

	"github.com/spf13/cobra"
)

func main() {
	raiz := &cobra.Command{Use: "tareas", Short: "Apunta lo que tienes que hacer"}
	raiz.CompletionOptions.DisableDefaultCmd = true
	raiz.AddCommand(
		&cobra.Command{Use: "agregar", Short: "Añade una tarea", Run: func(*cobra.Command, []string) {}},
		&cobra.Command{Use: "listar", Short: "Muestra las pendientes", Run: func(*cobra.Command, []string) {}},
	)
	raiz.SetArgs([]string{"--help"})
	raiz.SetOut(os.Stdout)
	raiz.Execute()
}
