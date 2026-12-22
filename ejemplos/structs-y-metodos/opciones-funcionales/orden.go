package main

import "fmt"

type Conf struct{ n int }

func Con(n int) func(*Conf) { return func(c *Conf) { c.n = n } }

func Nuevo(ops ...func(*Conf)) Conf {
	c := Conf{n: 1}
	for _, op := range ops {
		op(&c)
	}
	return c
}

func main() {
	fmt.Println(Nuevo().n, Nuevo(Con(5), Con(8)).n)
}
