package main

import (
	"bytes"
	"fmt"
)

func main() {
	grande := make([]byte, 1_000_000)
	trozo := grande[:3]
	copia := bytes.Clone(trozo)
	fmt.Println(len(trozo), cap(trozo), len(copia), cap(copia) < 100)
}
