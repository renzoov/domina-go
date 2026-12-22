package main

import "fmt"

func convertir[S ~int | ~float64, E ~int | ~float64](x E) S {
	return S(x)
}

func main() {
	f := convertir[float64](7) // aquí
	fmt.Printf("%T %v\n", f, f/2)
}
