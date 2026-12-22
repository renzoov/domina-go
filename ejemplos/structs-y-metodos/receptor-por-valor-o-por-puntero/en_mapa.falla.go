package main

import "fmt"

type Cuenta struct{ Saldo int }

func (c *Cuenta) Depositar(monto int) { c.Saldo += monto }

func main() {
	cuentas := map[string]Cuenta{"ana": {100}}
	cuentas["ana"].Depositar(50)
	fmt.Println(cuentas)
}
