package main

import "fmt"

type Cuenta struct{ Saldo int }

func (c *Cuenta) Depositar(monto int) {
	c.Saldo += monto
}

func main() {
	c := Cuenta{Saldo: 100}
	c.Depositar(20)
	fmt.Println(c.Saldo)
}
