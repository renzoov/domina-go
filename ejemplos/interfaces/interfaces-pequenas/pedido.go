package main

import "fmt"

type Estado int

const (
	Pendiente Estado = iota
	Enviado
)

func (e Estado) String() string {
	if e == Enviado {
		return "enviado"
	}
	return "pendiente"
}

func main() {
	fmt.Println(Pendiente, Enviado)
	fmt.Printf("El pedido está %v\n", Enviado)
}
