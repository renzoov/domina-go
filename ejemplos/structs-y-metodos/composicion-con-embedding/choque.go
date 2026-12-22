package main

import "fmt"

type Base struct{ ID int }

type Pedido struct {
	Base
	ID string
}

func main() {
	p := Pedido{Base{7}, "A-7"}
	fmt.Println(p.ID, p.Base.ID)
}
