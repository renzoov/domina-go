package main

import "fmt"

type Registro struct{ lineas []string }

func (r *Registro) Anotar(s string) { r.lineas = append(r.lineas, s) }

type Pedido struct {
	Registro
	Numero int
}

func main() {
	p := Pedido{Numero: 7}
	p.Anotar("creado")
	p.Anotar("pagado")
	fmt.Println(p.Numero, p.lineas)
}
