package main

import "fmt"

func main() {
	datos := []string{"1", "dos", "3", "cuatro", ""}
	malos := 0

	// Convierte cada dato y mira el error

	fmt.Println(len(datos), "datos,", malos, "malos")
}
