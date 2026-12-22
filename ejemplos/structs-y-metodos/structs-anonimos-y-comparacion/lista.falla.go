package main

import "fmt"

type Caja struct {
	Cosas []string
}

func main() {
	a := Caja{}
	b := Caja{}
	fmt.Println(len(a.Cosas), len(b.Cosas))
	fmt.Println(a == b)
}
