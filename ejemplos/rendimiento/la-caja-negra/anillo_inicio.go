package main

import "fmt"

type nota struct {
	seg   int
	texto string
}

type Caja struct {
	Edad  int
	notas []nota
}

func (c *Caja) Anotar(seg int, texto string) {
	c.notas = append(c.notas, nota{seg, texto})
}

func (c *Caja) Volcar(ahora int) []string {
	return nil
}

func main() {
	c := Caja{Edad: 5}
	for i := range 10 {
		c.Anotar(i, fmt.Sprint("e", i))
	}
	fmt.Println(c.Volcar(9), len(c.notas) < 10)
}
