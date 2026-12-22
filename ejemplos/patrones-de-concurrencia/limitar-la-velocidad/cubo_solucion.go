package main

import "fmt"

type Cubo struct {
	Fichas, Max int
}

func (c *Cubo) Pedir() bool {
	if c.Fichas == 0 {
		return false
	}
	c.Fichas--
	return true
}

func (c *Cubo) Reponer(n int) {
	c.Fichas = min(c.Fichas+n, c.Max)
}

func main() {
	c := &Cubo{Fichas: 2, Max: 3}
	fmt.Println(c.Pedir(), c.Pedir(), c.Pedir())
	c.Reponer(10)
	fmt.Println(c.Fichas)
}
