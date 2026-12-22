package main

import "fmt"

type Pago interface {
	Cobrar(monto int) string
}

type Tarjeta struct{}

func (Tarjeta) Cobrar(monto int) string {
	return fmt.Sprint("tarjeta: ", monto)
}

type Efectivo struct{}

func (Efectivo) Cobrar(monto int) string {
	return fmt.Sprint("efectivo: ", monto)
}

func main() {
	for _, p := range []Pago{Tarjeta{}, Efectivo{}} {
		fmt.Println(p.Cobrar(30))
	}
}
