package main

import "fmt"

func main() {
	total := 100
	socio := true
	if socio {
		total := total - 20
		fmt.Println("Con descuento:", total)
	}
	fmt.Println("A pagar:", total)
}
