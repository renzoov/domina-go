package main

import "fmt"

type Cuenta struct{ Saldo int }

func depositar(c *Cuenta, monto int) {
	c.Saldo += monto
}

func main() {
	mia := Cuenta{Saldo: 100}
	depositar(&mia, 50)
	fmt.Println(mia.Saldo)
}
