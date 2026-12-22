package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func nueva() *cobra.Command {
	raiz := &cobra.Command{Use: "tareas", Short: "Apunta lo que tienes que hacer"}

	var urgente bool
	agregar := &cobra.Command{
		Use:   "agregar TEXTO",
		Short: "Añade una tarea",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), "agregada:", args[0], "urgente:", urgente)
			return nil
		},
	}
	agregar.Flags().BoolVarP(&urgente, "urgente", "u", false, "va primero")
	raiz.AddCommand(agregar)
	return raiz
}

func main() {
	raiz := nueva()
	raiz.SetArgs([]string{"agregar", "comprar pan", "--urgente"}) // en la vida real, sobra
	raiz.SetOut(os.Stdout)
	if err := raiz.Execute(); err != nil {
		os.Exit(1)
	}
}
