package main

import "fmt"

type Contador struct{ N int }

func (c *Contador) Sumar() { c.N++ }

func main() {
	var c Contador
	c.Sumar()
	c.Sumar()
	fmt.Println(c.N)
}
