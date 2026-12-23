package main

import (
	"bufio"
	"io"
	"strings"
)

// Hallazgo es una línea que contiene lo que buscas.
type Hallazgo struct {
	Linea int
	Texto string
}

// Buscar da las líneas de r que contienen el texto. Con sinCaso, «Go» y «go» son lo mismo.
func Buscar(r io.Reader, texto string, sinCaso bool) ([]Hallazgo, error) {
	if sinCaso {
		texto = strings.ToLower(texto)
	}
	var hallazgos []Hallazgo
	lineas := bufio.NewScanner(r)
	lineas.Buffer(nil, 16<<20) // hay archivos con líneas larguísimas
	for n := 1; lineas.Scan(); n++ {
		linea := lineas.Text()
		donde := linea
		if sinCaso {
			donde = strings.ToLower(linea)
		}
		if strings.Contains(donde, texto) {
			hallazgos = append(hallazgos, Hallazgo{n, linea})
		}
	}
	return hallazgos, lineas.Err()
}
