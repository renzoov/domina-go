package main

import "fmt"

type Caja struct{ N int }

func main() {
	a := Caja{1}
	b := a
	c := &a
	b.N = 5
	c.N = 7
	fmt.Println(a.N, b.N)
}
