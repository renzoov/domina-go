package main

import "errors"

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
	// Paso 2: escribe aquí
	return 0, nil
}

// Dibujar escribe el árbol con un paréntesis por operación.
func Dibujar(n Nodo) string {
	// Paso 3: escribe aquí
	return ""
}
