package main

import "fmt"

type Conjunto[T comparable] map[T]struct{}

func (c Conjunto[T]) Poner(x T)      { c[x] = struct{}{} }
func (c Conjunto[T]) Tiene(x T) bool { _, ok := c[x]; return ok }

func main() {
	c := Conjunto[string]{}
	c.Poner("ana")
	c.Poner("ana")
	fmt.Println(len(c), c.Tiene("ana"), c.Tiene("beto"))
}
