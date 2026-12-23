package main

import (
	"errors"
	"fmt"
)

// Valor es un int, un string o un bool.
type Valor any

// Entorno guarda las variables del programa.
type Entorno map[string]Valor

// Expresion es cualquier cosa que da un valor.
type Expresion interface {
	Evaluar(e Entorno) (Valor, error)
}

type Literal struct{ Valor Valor }

type Variable struct {
	Nombre string
	Linea  int
}

type Binaria struct {
	Signo    string
	Izq, Der Expresion
	Linea    int
}

// Evaluar un literal es fácil: ya es un valor.
func (l Literal) Evaluar(e Entorno) (Valor, error) {
	return l.Valor, nil
}

// Evaluar busca la variable. Si no existe, da un error con su línea.
func (v Variable) Evaluar(e Entorno) (Valor, error) {
	valor, ok := e[v.Nombre]
	if !ok {
		return nil, fmt.Errorf("línea %d: no existe «%s»", v.Linea, v.Nombre)
	}
	return valor, nil
}

// Evaluar calcula los dos lados y llama a operar.
func (b Binaria) Evaluar(e Entorno) (Valor, error) {
	izq, err := b.Izq.Evaluar(e)
	if err != nil {
		return nil, err
	}
	der, err := b.Der.Evaluar(e)
	if err != nil {
		return nil, err
	}
	v, err := operar(b.Signo, izq, der)
	if err != nil {
		return nil, fmt.Errorf("línea %d: %w", b.Linea, err)
	}
	return v, nil
}

// operar aplica un signo a dos valores. Ya está hecha.
var operar = func(signo string, a, b Valor) (Valor, error) {
	switch signo {
	case "==":
		return a == b, nil
	case "!=":
		return a != b, nil
	}
	s, esTexto := a.(string)
	if t, ok := b.(string); ok && esTexto && signo == "+" {
		return s + t, nil
	}
	x, ok1 := a.(int)
	y, ok2 := b.(int)
	if !ok1 || !ok2 {
		return nil, fmt.Errorf("no sé hacer %v %s %v", a, signo, b)
	}
	switch signo {
	case "+":
		return x + y, nil
	case "-":
		return x - y, nil
	case "*":
		return x * y, nil
	case "/":
		if y == 0 {
			return nil, errors.New("no se puede dividir entre cero")
		}
		return x / y, nil
	case "<":
		return x < y, nil
	case ">":
		return x > y, nil
	case "<=":
		return x <= y, nil
	case ">=":
		return x >= y, nil
	}
	return nil, fmt.Errorf("no conozco el signo %s", signo)
}
