package main

import (
	"errors"
	"fmt"
)

func ejecutar(args []string) error {
	ordenes := map[string]func([]string) error{
		"agregar": func(a []string) error { fmt.Println("agrego", a); return nil },
		"listar":  func(a []string) error { fmt.Println("listo todo"); return nil },
	}
	if len(args) == 0 {
		return errors.New("falta la orden")
	}
	orden, ok := ordenes[args[0]]
	if !ok {
		return fmt.Errorf("no conozco %q", args[0])
	}
	return orden(args[1:])
}

func main() {
	fmt.Println(ejecutar([]string{"agregar", "pan", "té"}))
	fmt.Println(ejecutar([]string{"borrar"}))
	fmt.Println(ejecutar(nil))
}
