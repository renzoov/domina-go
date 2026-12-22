package main

import "fmt"

func main() {
	tasa := 10
	calcular := func(x int) int { return x * tasa }
	tasa = 3
	fmt.Println(calcular(5))
}
