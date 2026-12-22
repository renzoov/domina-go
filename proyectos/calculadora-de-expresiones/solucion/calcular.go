package main

import "errors"

// Calcular lee una cuenta escrita y dice cuánto da.
func Calcular(texto string) (float64, error) {
	fichas, err := Partir(texto)
	if err != nil {
		return 0, err
	}
	l := &lector{fichas: fichas}
	arbol, err := l.suma()
	if err != nil {
		return 0, err
	}
	if l.mira() != "" {
		return 0, errors.New("sobra «" + l.mira() + "»")
	}
	return arbol.Valor()
}
