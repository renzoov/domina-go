package main

import "fmt"

func intercambiar(a, b *int) {
	*a, *b = *b, *a
}

func main() {
	x, y := 1, 2
	intercambiar(&x, &y)
	fmt.Println(x, y)
}
