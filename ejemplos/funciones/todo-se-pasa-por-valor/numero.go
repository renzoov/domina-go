package main

import "fmt"

func subir(n int) {
	n = n + 100
}

func main() {
	puntos := 5
	subir(puntos)
	fmt.Println(puntos)
}
