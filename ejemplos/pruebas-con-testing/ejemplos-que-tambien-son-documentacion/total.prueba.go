package main

import "fmt"

type Carrito struct{ precios []int }

func (c *Carrito) Agregar(precio int) { c.precios = append(c.precios, precio) }

func (c *Carrito) Total() int {
	t := 0
	for _, p := range c.precios {
		t += p
	}
	return t
}

func ExampleCarrito_Total() {
	var c Carrito
	c.Agregar(30)
	c.Agregar(12)
	fmt.Println(c.Total())
	// Output: 42
}
