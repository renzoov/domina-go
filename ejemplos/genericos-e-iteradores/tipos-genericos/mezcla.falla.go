package main

import "fmt"

type Caja[T any] struct{ Valor T }

func main() {
	a := Caja[int]{5}
	b := Caja[string]{"cinco"}
	fmt.Println(a.Valor, b.Valor)
	a = b
}
