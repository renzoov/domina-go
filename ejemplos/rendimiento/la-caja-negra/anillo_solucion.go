package main

import (
	"fmt"
	"slices"
)

type nota struct {
	seg   int
	texto string
}

type Caja struct {
	Edad  int
	notas []nota
}

func (c *Caja) Anotar(seg int, texto string) {
	c.limpiar(seg)
	c.notas = append(c.notas, nota{seg, texto})
}

func (c *Caja) limpiar(ahora int) {
	c.notas = slices.DeleteFunc(c.notas, func(n nota) bool { return n.seg <= ahora-c.Edad })
}

func (c *Caja) Volcar(ahora int) []string {
	c.limpiar(ahora)
	var r []string
	for _, n := range c.notas {
		r = append(r, n.texto)
	}
	return r
}

func main() {
	c := Caja{Edad: 5}
	for i := range 10 {
		c.Anotar(i, fmt.Sprint("e", i))
	}
	fmt.Println(c.Volcar(9), len(c.notas) < 10)
}
