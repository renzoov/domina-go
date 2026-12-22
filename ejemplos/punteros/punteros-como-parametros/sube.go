package main

import "fmt"

func subir(n *int) {
	*n += 10
}

func main() {
	puntos := 5
	subir(&puntos)
	subir(&puntos)
	fmt.Println(puntos)
}
