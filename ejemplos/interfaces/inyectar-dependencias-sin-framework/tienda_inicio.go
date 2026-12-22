package main

import "fmt"

type Avisador interface{ Avisar(texto string) }

type Correo struct{}

func (Correo) Avisar(t string) { fmt.Println("enviando correo:", t) }

type Prueba struct{ recibidos []string }

func (p *Prueba) Avisar(t string) { p.recibidos = append(p.recibidos, t) }

type Tienda struct{ aviso Avisador }

func NuevaTienda(a Avisador) *Tienda {
	return &Tienda{aviso: Correo{}}
}

func (t *Tienda) Vender(cosa string) { t.aviso.Avisar("vendido " + cosa) }

func main() {
	falso := &Prueba{}
	NuevaTienda(falso).Vender("pan")
	fmt.Println(falso.recibidos)
}
