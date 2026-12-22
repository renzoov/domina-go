package main

import "fmt"

func rebaja(porciento int) func(int) int {
	return func(precio int) int {
		return precio - precio*porciento/100
	}
}

func main() {
	verano := rebaja(20)
	liquidacion := rebaja(50)
	fmt.Println(verano(100), liquidacion(100))
}
