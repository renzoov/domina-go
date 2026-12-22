package main

import (
	"crypto"
	"crypto/mldsa"
	"crypto/rand"
	"fmt"
)

func main() {
	k, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		panic(err)
	}
	mensaje := []byte("factura 7")
	firma, err := k.Sign(rand.Reader, mensaje, crypto.Hash(0))

	fmt.Println(len(firma), "bytes de firma", err)
	fmt.Println(mldsa.Verify(k.PublicKey(), mensaje, firma, nil))
	fmt.Println(mldsa.Verify(k.PublicKey(), []byte("factura 8"), firma, nil))
}
