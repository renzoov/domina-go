package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
)

func main() {
	var destino bytes.Buffer
	z := gzip.NewWriter(&destino)
	z.Write(bytes.Repeat([]byte("hola "), 1000))
	if err := z.Close(); err != nil {
		fmt.Println(err)
	}
	fmt.Println("¿menos de 100 bytes?", destino.Len() < 100)

	r, err := gzip.NewReader(&destino)
	if err != nil {
		fmt.Println(err)
		return
	}
	datos, _ := io.ReadAll(r)
	fmt.Println(len(datos))
}
