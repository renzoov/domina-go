package main

import "fmt"

func accion(color string) string {
	switch color {
	case "verde":
		return "avanza"
	case "amarillo":
		return "frena"
	case "rojo":
		return "para"
	default:
		return "cuidado"
	}
}

func main() {
	fmt.Println(accion("verde"), accion("amarillo"), accion("rojo"), accion("azul"))
}
