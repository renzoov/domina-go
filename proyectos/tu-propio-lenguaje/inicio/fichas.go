package main

// Los tipos de ficha que tiene tu lenguaje.
const (
	Numero = "número" // 42
	Texto  = "texto"  // "hola", ya sin comillas
	Nombre = "nombre" // x, sea, mientras
	Signo  = "signo"  // + - * / = == != < > <= >= { } ( )
	Fin    = "fin"    // no queda nada
)

// Ficha es un trozo del programa. La línea sirve para los errores.
type Ficha struct {
	Tipo, Texto string
	Linea       int
}

// Partir corta el programa en fichas. La última es siempre de tipo Fin.
func Partir(codigo string) ([]Ficha, error) {
	// Paso 1: escribe aquí
	return []Ficha{{Tipo: Fin, Linea: 1}}, nil
}
