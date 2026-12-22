package main

import "fmt"

func sumar(titulo string, numeros ...int) {
	total := 0
	for _, n := range numeros {
		total += n
	}
	fmt.Println(titulo, total)
}

func main() {
	sumar("Notas:", 7, 9, 10)
	sumar("Una:", 5)
	sumar("Nada:")
}
