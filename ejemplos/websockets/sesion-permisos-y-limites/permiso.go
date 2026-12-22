package main

import (
	"errors"
	"fmt"
)

type Orden struct{ Accion, Sala string }

func puede(usuario string, o Orden, dueños map[string]string) error {
	switch o.Accion {
	case "escribir":
		return nil
	case "borrar":
		if dueños[o.Sala] != usuario {
			return errors.New("solo quien creó la sala")
		}
		return nil
	}
	return fmt.Errorf("no conozco %q", o.Accion)
}

func main() {
	dueños := map[string]string{"go": "ana"}
	fmt.Println(puede("beto", Orden{"escribir", "go"}, dueños))
	fmt.Println(puede("beto", Orden{"borrar", "go"}, dueños))
	fmt.Println(puede("beto", Orden{"formatear", "go"}, dueños))
}
