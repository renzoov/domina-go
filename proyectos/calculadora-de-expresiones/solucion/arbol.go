package main

import (
	"errors"
	"fmt"
)

var ErrCero = errors.New("no se puede dividir entre cero")

// Nodo es cualquier cosa que sabe decir cuánto vale.
type Nodo interface {
	Valor() (float64, error)
}

// Numero es una hoja del árbol.
type Numero float64

// Operacion une dos nodos con un signo.
type Operacion struct {
	Signo    string
	Izq, Der Nodo
}

// Valor de un número: él mismo.
func (n Numero) Valor() (float64, error) {
	return float64(n), nil
}

// Valor calcula los dos lados y después aplica el signo.
func (o Operacion) Valor() (float64, error) {
	a, err := o.Izq.Valor()
	if err != nil {
		return 0, err
	}
	b, err := o.Der.Valor()
	if err != nil {
		return 0, err
	}
	switch o.Signo {
	case "+":
		return a + b, nil
	case "-":
		return a - b, nil
	case "*":
		return a * b, nil
	case "/":
		if b == 0 {
			return 0, ErrCero
		}
		return a / b, nil
	}
	return 0, errors.New("signo desconocido: " + o.Signo)
}

// Dibujar escribe el árbol con un paréntesis por operación.
func Dibujar(n Nodo) string {
	switch n := n.(type) {
	case Numero:
		return fmt.Sprint(float64(n))
	case Operacion:
		return "(" + Dibujar(n.Izq) + " " + n.Signo + " " + Dibujar(n.Der) + ")"
	}
	return "?"
}
