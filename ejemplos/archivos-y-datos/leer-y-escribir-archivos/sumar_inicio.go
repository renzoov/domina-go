package main

import (
	"fmt"
	"os"
)

func anotar(nombre, linea string) error {
	f, err := os.OpenFile(nombre, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	// Escribe la línea y cierra. Cerrar también puede fallar.
	return f.Close()
}

func main() {
	os.Remove("diario.txt")
	fmt.Println(anotar("diario.txt", "lunes"), anotar("diario.txt", "martes"))
	b, _ := os.ReadFile("diario.txt")
	fmt.Print(string(b))
}
