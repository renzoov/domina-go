package main

import "github.com/spf13/cobra"

// Ordenes crea el programa con sus órdenes: agregar, ver, hecha y borrar.
// Cada una lee la lista de la ruta y, si la cambia, la guarda.
func Ordenes(ruta string) *cobra.Command {
	raiz := &cobra.Command{Use: "tareas", Short: "Tus tareas, en la terminal", SilenceUsage: true}
	// Paso 3: escribe aquí
	return raiz
}
