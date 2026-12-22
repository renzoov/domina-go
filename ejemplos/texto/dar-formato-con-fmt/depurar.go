package main

import "fmt"

type Punto struct{ X, Y int }

func main() {
	p := Punto{3, 4}
	fmt.Printf("%v\n%+v\n%#v\n%T\n", p, p, p, p)
}
