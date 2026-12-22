package main

import (
	"errors"
	"fmt"
)

type Aviso interface{ Enviar(texto string) error }

type Pantalla struct{}

func (Pantalla) Enviar(t string) error {
	fmt.Println("pantalla:", t)
	return nil
}

type Roto struct{}

func (Roto) Enviar(string) error { return errors.New("sin señal") }

// Varios guarda muchos avisos y es, a su vez, un Aviso.
// Envía a todos y devuelve el último error, o nil.
type Varios []Aviso

func (v Varios) Enviar(t string) error {
	var ultimo error
	for _, a := range v {
		if err := a.Enviar(t); err != nil {
			ultimo = err
		}
	}
	return ultimo
}

func main() {
	var a Aviso = Varios{Pantalla{}, Roto{}, Pantalla{}}
	fmt.Println(a.Enviar("hola"))
	fmt.Println(Varios{Pantalla{}}.Enviar("bien"))
}
