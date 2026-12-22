package main

import (
	"encoding/binary"
	"errors"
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
	for len(b) > 0 {
		etiqueta, n := binary.Uvarint(b)
		if n <= 0 {
			return p, errors.New("mensaje cortado")
		}
		b = b[n:]
		valor, n := binary.Uvarint(b) // el número, o el largo del texto
		if n <= 0 {
			return p, errors.New("mensaje cortado")
		}
		b = b[n:]
		campo, tipo := etiqueta>>3, etiqueta&7
		if tipo == 0 {
			if campo == 1 {
				p.ID = valor
			}
			continue
		}
		if valor > uint64(len(b)) {
			return p, errors.New("mensaje cortado")
		}
		if campo == 2 {
			p.Nombre = string(b[:valor])
		}
		b = b[valor:]
	}
	return p, nil
}

func main() {
	b := escribir(Producto{300, "té"}, "¡hola!")
	fmt.Printf("%d bytes\n", len(b))
	fmt.Println(leer(b))
	_, err := leer(b[:len(b)-1])
	fmt.Println(err)
}
