package main

import "io"

// Hallazgo es una línea que contiene lo que buscas.
type Hallazgo struct {
	Linea int
	Texto string
}

// Buscar da las líneas de r que contienen el texto. Con sinCaso, «Go» y «go» son lo mismo.
func Buscar(r io.Reader, texto string, sinCaso bool) ([]Hallazgo, error) {
	// Paso 1: escribe aquí
	return nil, nil
}
