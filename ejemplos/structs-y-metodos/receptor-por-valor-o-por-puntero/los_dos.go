package main

import "fmt"

type Cuenta struct{ Saldo int }

func (c *Cuenta) Depositar(monto int) { c.Saldo += monto }
func (c Cuenta) Resumen() string      { return fmt.Sprint("Saldo: ", c.Saldo) }

func main() {
	mia := Cuenta{Saldo: 100}
	mia.Depositar(50)
	fmt.Println(mia.Resumen())
}
