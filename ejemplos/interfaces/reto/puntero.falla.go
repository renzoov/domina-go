package main

type Sumador interface{ Sumar() }

type Marca struct{ n int }

func (m *Marca) Sumar() { m.n++ }

func main() {
	m := &Marca{}
	var a Sumador = m
	a.Sumar()
	var b Sumador = Marca{}
	b.Sumar()
}
