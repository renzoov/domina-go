package main

import "fmt"

func accion(color string) string {
	return "cuidado"
}

func main() {
	fmt.Println(accion("verde"), accion("amarillo"), accion("rojo"), accion("azul"))
}
