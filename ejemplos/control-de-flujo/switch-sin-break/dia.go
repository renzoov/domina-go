package main

import "fmt"

func main() {
	dia := "sábado"
	switch dia {
	case "sábado", "domingo":
		fmt.Println("descanso")
	case "lunes":
		fmt.Println("reunión")
	default:
		fmt.Println("trabajo")
	}
}
