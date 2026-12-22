package main

import "fmt"

type Avisador interface {
	Avisar(texto string)
}

type Tienda struct{ aviso Avisador }

func NuevaTienda(a Avisador) *Tienda { return &Tienda{a} }

func (t *Tienda) Vender(cosa string) {
	t.aviso.Avisar("Se vendió " + cosa)
}

type Pantalla struct{}

func (Pantalla) Avisar(texto string) { fmt.Println("»", texto) }

type Silencio struct{ veces int }

func (s *Silencio) Avisar(string) { s.veces++ }

func main() {
	NuevaTienda(Pantalla{}).Vender("café")

	s := &Silencio{}
	t := NuevaTienda(s)
	t.Vender("pan")
	t.Vender("té")
	fmt.Println("avisos en silencio:", s.veces)
}
