package main

import "fmt"

func main() {
	colores := [3]string{"rojo", "verde", "azul"}
	primos := [...]int{2, 3, 5, 7} // Go cuenta por ti

	fmt.Println(colores[1], len(colores))
	fmt.Println(primos, len(primos))
	fmt.Println(primos == [4]int{2, 3, 5, 7})
}
