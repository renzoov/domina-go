package main

import (
	"bytes"
	"crypto/mlkem"
	"fmt"
)

func main() {
	ana, err := mlkem.GenerateKey768()
	if err != nil {
		panic(err)
	}
	candado := ana.EncapsulationKey() // público

	secretoLeo, caja := candado.Encapsulate() // Leo
	secretoAna, err := ana.Decapsulate(caja)  // Ana

	fmt.Println(bytes.Equal(secretoLeo, secretoAna), err)
	fmt.Println(len(candado.Bytes()), "bytes de candado,", len(caja), "de caja")
}
