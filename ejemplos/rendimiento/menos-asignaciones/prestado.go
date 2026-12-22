package main

import (
	"bytes"
	"fmt"
	"sync"
)

var hojas = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func Saludo(nombre string) string {
	b := hojas.Get().(*bytes.Buffer)
	defer hojas.Put(b)
	b.Reset() // puede traer restos de antes
	b.WriteString("Hola, ")
	b.WriteString(nombre)
	return b.String() // una copia: b se puede reutilizar
}

func main() {
	fmt.Println(Saludo("Ana"))
	fmt.Println(Saludo("Leo"))
}
