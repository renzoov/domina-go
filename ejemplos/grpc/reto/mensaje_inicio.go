package main

import (
	"encoding/binary"
	"fmt"
)

type Producto struct {
	ID     uint64
	Nombre string
}

func escribir(p Producto, extra string) []byte {
	b := binary.AppendUvarint(nil, 1<<3|0) // campo 1, número
	b = binary.AppendUvarint(b, p.ID)
	b = binary.AppendUvarint(b, 9<<3|2) // campo 9: de una versión futura
	b = binary.AppendUvarint(b, uint64(len(extra)))
	b = append(b, extra...)
	b = binary.AppendUvarint(b, 2<<3|2) // campo 2, texto
	b = binary.AppendUvarint(b, uint64(len(p.Nombre)))
	return append(b, p.Nombre...)
}

func leer(b []byte) (Producto, error) {
	var p Producto
	return p, nil
}

func main() {
	b := escribir(Producto{300, "té"}, "¡hola!")
	fmt.Printf("%d bytes\n", len(b))
	fmt.Println(leer(b))
	_, err := leer(b[:len(b)-1])
	fmt.Println(err)
}
