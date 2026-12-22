package main

import (
	"bytes"
	"fmt"
	"io"
)

func leer(r io.Reader) (string, error) {
	var cab [2]byte
	if _, err := io.ReadFull(r, cab[:]); err != nil {
		return "", err
	}
	largo := int(cab[1] & 0x7f)
	var mascara [4]byte
	if _, err := io.ReadFull(r, mascara[:]); err != nil {
		return "", err
	}
	datos := make([]byte, largo)
	if _, err := io.ReadFull(r, datos); err != nil {
		return "", err
	}
	for i := range datos {
		datos[i] ^= mascara[i%4]
	}
	return string(datos), nil
}

func main() {
	trama := []byte{0x81, 0x85, 0x37, 0xfa, 0x21, 0x3d, 0x7f, 0x9f, 0x4d, 0x51, 0x58}
	fmt.Println(leer(bytes.NewReader(trama)))
}
