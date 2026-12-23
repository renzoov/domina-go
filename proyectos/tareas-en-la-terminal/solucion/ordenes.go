package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

// Ordenes crea el programa con sus órdenes: agregar, ver, hecha y borrar.
// Cada una lee la lista de la ruta y, si la cambia, la guarda.
func Ordenes(ruta string) *cobra.Command {
	raiz := &cobra.Command{Use: "tareas", Short: "Tus tareas, en la terminal", SilenceUsage: true}

	cambiar := func(hazlo func(*Lista) error) error {
		l, err := Cargar(ruta)
		if err != nil {
			return err
		}
		if err := hazlo(&l); err != nil {
			return err
		}
		return Guardar(ruta, l)
	}
	// Las órdenes que reciben un número son iguales, salvo lo que hacen con él
	conNumero := func(uso, ayuda string, hazlo func(l *Lista, id int) error) *cobra.Command {
		return &cobra.Command{Use: uso, Short: ayuda, Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error {
			id, err := strconv.Atoi(args[0])
			if err != nil {
				return fmt.Errorf("%q no es un número", args[0])
			}
			return cambiar(func(l *Lista) error { return hazlo(l, id) })
		}}
	}

	raiz.AddCommand(
		&cobra.Command{Use: "agregar TEXTO", Short: "Apunta una tarea", Args: cobra.MinimumNArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			return cambiar(func(l *Lista) error {
				t, err := l.Agregar(strings.Join(args, " "))
				if err == nil {
					fmt.Fprintf(cmd.OutOrStdout(), "Apuntada con el número %d\n", t.ID)
				}
				return err
			})
		}},
		&cobra.Command{Use: "ver", Short: "Enseña las tareas", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
			l, err := Cargar(ruta)
			if err != nil {
				return err
			}
			for _, t := range l.Tareas {
				marca := " "
				if t.Hecha {
					marca = "x"
				}
				fmt.Fprintf(cmd.OutOrStdout(), "[%s] %d %s\n", marca, t.ID, t.Texto)
			}
			return nil
		}},
		conNumero("hecha NÚMERO", "Marca o desmarca una tarea", (*Lista).Marcar),
		conNumero("borrar NÚMERO", "Borra una tarea", (*Lista).Borrar),
	)
	return raiz
}
