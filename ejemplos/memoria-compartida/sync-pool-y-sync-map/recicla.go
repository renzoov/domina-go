package main

import (
	"bytes"
	"fmt"
	"sync"
)

var hojas = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func saludo(nombre string) string {
	b := hojas.Get().(*bytes.Buffer)
	b.Reset() // llega usada: límpiala
	defer hojas.Put(b)
	b.WriteString("Hola, ")
	b.WriteString(nombre)
	return b.String()
}

func main() {
	fmt.Println(saludo("Ana"))
	fmt.Println(saludo("Beto"))
}
