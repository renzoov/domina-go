package main

import (
	"bytes"
	"fmt"
)

func Codigo(archivo []byte) []byte {
	return bytes.Clone(archivo[:4])
}

func main() {
	c := Codigo(bytes.Repeat([]byte("GO27"), 250_000))
	fmt.Println(string(c), cap(c) < 100)
}
