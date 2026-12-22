package main

import "fmt"

type Estado int

const (
	Pendiente Estado = iota
	Enviado
	Entregado
)

func main() {
	pedido := Enviado
	fmt.Println(pedido)
	fmt.Println(pedido == Entregado)
}
