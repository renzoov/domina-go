package main

import "fmt"

type Caja struct{ n int }

func (c Caja) A()  { c.n = 10 }
func (c *Caja) B() { c.n++ }

func main() {
	c := Caja{1}
	c.A()
	c.B()
	fmt.Println(c.n)
}
