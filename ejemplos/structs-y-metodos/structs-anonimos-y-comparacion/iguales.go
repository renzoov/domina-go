package main

import "fmt"

type Punto struct{ X, Y int }

func main() {
	a := Punto{1, 2}
	b := Punto{1, 2}
	fmt.Println(a == b, &a == &b)
}
