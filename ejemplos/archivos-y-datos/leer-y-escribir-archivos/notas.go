package main

import (
	"fmt"
	"os"
)

func main() {
	err := os.WriteFile("notas.txt", []byte("Ana 18\nBeto 15\n"), 0o644)
	if err != nil {
		fmt.Println("no se pudo guardar:", err)
		return
	}
	datos, err := os.ReadFile("notas.txt")
	if err != nil {
		fmt.Println("no se pudo leer:", err)
		return
	}
	fmt.Print(string(datos))
}
