package main

import "fmt"

type Cubo struct {
	Fichas, Max int
}

func (c *Cubo) Pedir() bool {
	return true
}

func (c *Cubo) Reponer(n int) {
}

func main() {
	c := &Cubo{Fichas: 2, Max: 3}
	fmt.Println(c.Pedir(), c.Pedir(), c.Pedir())
	c.Reponer(10)
	fmt.Println(c.Fichas)
}
