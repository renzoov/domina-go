package main

import "fmt"

type Estado int

const (
	Pendiente Estado = iota
	Enviado
	Entregado
)

func (e Estado) String() string {
	return [...]string{"pendiente", "enviado", "entregado"}[e]
}

func main() {
	fmt.Println("El pedido está", Enviado)
}
