package main

import (
	"bytes"
	"fmt"
	"sync"
)

var hojas = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func Ficha(nombre string) []byte {
	b := hojas.Get().(*bytes.Buffer)
	defer hojas.Put(b)
	b.Reset()
	b.WriteString("Ficha de " + nombre)
	return b.Bytes()
}

func main() {
	fmt.Println(string(Ficha("Ana")))
}
