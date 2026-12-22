package main

import "fmt"

func ejecutar(args []string) error {
	ordenes := map[string]func([]string) error{
		"agregar": func(a []string) error { fmt.Println("agrego", a); return nil },
		"listar":  func(a []string) error { fmt.Println("listo todo"); return nil },
	}
	// Sin argumentos: errors.New("falta la orden")
	// Desconocida: fmt.Errorf("no conozco %q", …)
	_ = ordenes
	return nil
}

func main() {
	fmt.Println(ejecutar([]string{"agregar", "pan", "té"}))
	fmt.Println(ejecutar([]string{"borrar"}))
	fmt.Println(ejecutar(nil))
}
