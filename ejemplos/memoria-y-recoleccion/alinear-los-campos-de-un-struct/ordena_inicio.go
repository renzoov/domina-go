package main

import (
	"fmt"
	"unsafe"
)

type Lectura struct {
	Valida bool
	Valor  float64
	Canal  int16
	Hora   int64
	Alarma bool
}

func main() {
	l := Lectura{Valida: true, Valor: 1.5, Canal: 2, Hora: 99}
	fmt.Println(unsafe.Sizeof(l), l.Valor, l.Canal, l.Hora)
}
