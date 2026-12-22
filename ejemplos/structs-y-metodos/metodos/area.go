package main

import "fmt"

type Cuadro struct{ Lado int }

func (c Cuadro) Area() int { return c.Lado * c.Lado }

func main() {
	fmt.Println(Cuadro{3}.Area() + Cuadro{4}.Area())
}
