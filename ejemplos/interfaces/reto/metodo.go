package main

import "fmt"

type Verbo interface{ Hacer() string }

type F func() string

func (f F) Hacer() string { return f() }

func main() {
	var v Verbo = F(func() string { return "hecho" })
	fmt.Println(v.Hacer())
}
