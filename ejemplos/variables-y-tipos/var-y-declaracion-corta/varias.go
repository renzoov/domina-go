package main

import "fmt"

func main() {
	ancho, alto := 30, 20
	ancho, alto = alto, ancho // se intercambian
	fmt.Println(ancho, alto)

	var (
		color  = "azul"
		copias = 2
	)
	fmt.Println(color, copias)
}
