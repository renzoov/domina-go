package main

import (
	"crypto"
	"crypto/mldsa"
	"crypto/rand"
	"fmt"
)

func Comprobar(clave *mldsa.PublicKey, mensaje string, firma []byte) bool {
	return mldsa.Verify(clave, []byte(mensaje), firma, nil) == nil
}

func main() {
	k, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		panic(err)
	}
	firma, err := k.Sign(rand.Reader, []byte("pagar 10"), crypto.Hash(0))
	if err != nil {
		panic(err)
	}
	fmt.Println(Comprobar(k.PublicKey(), "pagar 10", firma))
	fmt.Println(Comprobar(k.PublicKey(), "pagar 1000", firma))
	fmt.Println(Comprobar(k.PublicKey(), "pagar 10", firma[1:]))
}
