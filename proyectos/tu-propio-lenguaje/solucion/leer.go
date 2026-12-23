package main

import (
	"fmt"
	"strconv"
)

// lector recorre las fichas de izquierda a derecha.
type lector struct {
	fichas []Ficha
	pos    int
}

// mira dice cuál es la ficha actual, sin pasar a la siguiente.
func (l *lector) mira() Ficha { return l.fichas[l.pos] }

// toma da la ficha actual y pasa a la siguiente. En la última se queda.
func (l *lector) toma() Ficha {
	f := l.mira()
	if f.Tipo != Fin {
		l.pos++
	}
	return f
}

// es dice si la ficha actual es esa palabra o ese signo.
func (l *lector) es(texto string) bool {
	f := l.mira()
	return f.Texto == texto && (f.Tipo == Nombre || f.Tipo == Signo)
}

// exige toma esa palabra o ese signo, o da un error si hay otra cosa.
func (l *lector) exige(texto string) error {
	if !l.es(texto) {
		return l.queja("«" + texto + "»")
	}
	l.toma()
	return nil
}

func (l *lector) queja(esperaba string) error {
	f := l.mira()
	if f.Tipo == Fin {
		return fmt.Errorf("línea %d: esperaba %s y se acabó el programa", f.Linea, esperaba)
	}
	return fmt.Errorf("línea %d: esperaba %s y encontré «%s»", f.Linea, esperaba, f.Texto)
}

// Estas palabras no pueden ser variables.
var reservadas = map[string]bool{"sea": true, "di": true, "si": true, "sino": true, "mientras": true}

// dato lee un número, un texto, una variable o algo entre paréntesis.
func (l *lector) dato() (Expresion, error) {
	f := l.mira()
	switch {
	case f.Tipo == Numero:
		l.toma()
		n, err := strconv.Atoi(f.Texto)
		if err != nil {
			return nil, fmt.Errorf("línea %d: %s es demasiado grande", f.Linea, f.Texto)
		}
		return Literal{n}, nil
	case f.Tipo == Texto:
		l.toma()
		return Literal{f.Texto}, nil
	case f.Tipo == Nombre && !reservadas[f.Texto]:
		l.toma()
		return Variable{f.Texto, f.Linea}, nil
	case l.es("("):
		l.toma()
		x, err := l.expresion(0)
		if err != nil {
			return nil, err
		}
		return x, l.exige(")")
	}
	return nil, l.queja("un valor")
}

// Cuanto mayor es la fuerza de un signo, antes se calcula.
var fuerza = map[string]int{
	"==": 1, "!=": 1,
	"<": 2, ">": 2, "<=": 2, ">=": 2,
	"+": 3, "-": 3,
	"*": 4, "/": 4,
}

// expresion lee datos y signos mientras el signo tenga más fuerza que «minimo».
func (l *lector) expresion(minimo int) (Expresion, error) {
	izq, err := l.dato()
	if err != nil {
		return nil, err
	}
	for {
		f := l.mira()
		if f.Tipo != Signo || fuerza[f.Texto] <= minimo {
			return izq, nil
		}
		l.toma()
		der, err := l.expresion(fuerza[f.Texto])
		if err != nil {
			return nil, err
		}
		izq = Binaria{f.Texto, izq, der, f.Linea}
	}
}

// simple lee las sentencias de una línea: sea, di y cambiar una variable. Ya está hecha.
func (l *lector) simple() (Sentencia, error) {
	if l.es("di") {
		l.toma()
		x, err := l.expresion(0)
		return Di{x}, err
	}
	nueva := l.es("sea")
	if nueva {
		l.toma()
	}
	f := l.mira()
	if f.Tipo != Nombre || reservadas[f.Texto] {
		return nil, l.queja("una sentencia")
	}
	l.toma()
	if err := l.exige("="); err != nil {
		return nil, err
	}
	x, err := l.expresion(0)
	return Asigna{f.Texto, x, nueva, f.Linea}, err
}

// bloque lee las sentencias que hay entre { y }.
func (l *lector) bloque() ([]Sentencia, error) {
	if err := l.exige("{"); err != nil {
		return nil, err
	}
	var lista []Sentencia
	for !l.es("}") {
		if l.mira().Tipo == Fin {
			return nil, l.queja("«}»")
		}
		s, err := l.sentencia()
		if err != nil {
			return nil, err
		}
		lista = append(lista, s)
	}
	l.toma()
	return lista, nil
}

// sentencia lee un si, un mientras o una sentencia simple.
func (l *lector) sentencia() (Sentencia, error) {
	esSi := l.es("si")
	if !esSi && !l.es("mientras") {
		return l.simple()
	}
	l.toma()
	condicion, err := l.expresion(0)
	if err != nil {
		return nil, err
	}
	cuerpo, err := l.bloque()
	if err != nil {
		return nil, err
	}
	if !esSi {
		return Mientras{condicion, cuerpo}, nil
	}
	var sino []Sentencia
	if l.es("sino") {
		l.toma()
		if sino, err = l.bloque(); err != nil {
			return nil, err
		}
	}
	return Si{condicion, cuerpo, sino}, nil
}
