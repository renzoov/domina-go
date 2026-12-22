package main

import (
	"errors"
	"strconv"
)

// lector recorre las fichas de izquierda a derecha.
type lector struct {
	fichas []string
	pos    int
}

// mira dice cuál es la ficha actual, sin pasar a la siguiente. Al final da "".
func (l *lector) mira() string {
	if l.pos >= len(l.fichas) {
		return ""
	}
	return l.fichas[l.pos]
}

// toma da la ficha actual y pasa a la siguiente.
func (l *lector) toma() string {
	f := l.mira()
	l.pos++
	return f
}

// dato lee un número, o lo que haya entre paréntesis.
func (l *lector) dato() (Nodo, error) {
	f := l.toma()
	if f == "" {
		return nil, errors.New("la cuenta está a medias")
	}
	if f == "(" {
		return l.parentesis()
	}
	n, err := strconv.ParseFloat(f, 64)
	if err != nil {
		return nil, errors.New("esperaba un número y encontré «" + f + "»")
	}
	return Numero(n), nil
}

// producto lee datos unidos por * o /.
func (l *lector) producto() (Nodo, error) {
	izq, err := l.dato()
	if err != nil {
		return nil, err
	}
	for l.mira() == "*" || l.mira() == "/" {
		signo := l.toma()
		der, err := l.dato()
		if err != nil {
			return nil, err
		}
		izq = Operacion{Signo: signo, Izq: izq, Der: der}
	}
	return izq, nil
}

// suma lee productos unidos por + o -.
func (l *lector) suma() (Nodo, error) {
	izq, err := l.producto()
	if err != nil {
		return nil, err
	}
	for l.mira() == "+" || l.mira() == "-" {
		signo := l.toma()
		der, err := l.producto()
		if err != nil {
			return nil, err
		}
		izq = Operacion{Signo: signo, Izq: izq, Der: der}
	}
	return izq, nil
}

// parentesis lee lo que hay después de un "(", hasta su ")".
func (l *lector) parentesis() (Nodo, error) {
	dentro, err := l.suma()
	if err != nil {
		return nil, err
	}
	if l.toma() != ")" {
		return nil, errors.New("falta cerrar un paréntesis")
	}
	return dentro, nil
}
