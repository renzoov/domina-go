package main

import "fmt"

type Punto struct{ X, Y int }

func (p Punto) Suma() int { return p.X + p.Y }

func main() {
	p := Punto{X: 1, Y: 2}
	fmt.Println(p.Suma())
	fmt.Println(p.Z)
}
