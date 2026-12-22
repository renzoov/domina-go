package main

import "fmt"

type Puntos int

func doble[T int | float64](x T) T { return x * 2 }

func main() {
	fmt.Println(doble(4))
	fmt.Println(doble(2.5))
	fmt.Println(doble(Puntos(4)))
}
