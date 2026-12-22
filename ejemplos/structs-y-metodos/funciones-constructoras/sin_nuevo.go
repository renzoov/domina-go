package main

import "fmt"

type Cola struct{ items []string }

func (c *Cola) Entrar(s string) { c.items = append(c.items, s) }
func (c *Cola) Largo() int      { return len(c.items) }

func main() {
	var c Cola
	c.Entrar("Ana")
	c.Entrar("Beto")
	fmt.Println(c.Largo())
}
