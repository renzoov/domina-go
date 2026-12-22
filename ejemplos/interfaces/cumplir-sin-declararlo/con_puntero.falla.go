package main

type Contador interface{ Sumar() }

type Reloj struct{ n int }

func (r *Reloj) Sumar() { r.n++ }

func main() {
	var c Contador = Reloj{}
	c.Sumar()
}
