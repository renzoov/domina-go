package main

import "fmt"

type Punto struct{ X, Y int }

func main() {
	a := Punto{1, 2}
	b := a
	b.X = 50
	fmt.Println(a.X, b.X)
}
