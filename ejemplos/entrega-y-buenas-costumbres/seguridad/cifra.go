package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
)

func main() {
	clave := make([]byte, 32)
	rand.Read(clave) // de crypto/rand
	bloque, err := aes.NewCipher(clave)
	if err != nil {
		fmt.Println(err)
		return
	}
	gcm, err := cipher.NewGCMWithRandomNonce(bloque)
	if err != nil {
		fmt.Println(err)
		return
	}
	cerrado := gcm.Seal(nil, nil, []byte("mi secreto"), nil)
	abierto, err := gcm.Open(nil, nil, cerrado, nil)
	fmt.Println(string(abierto), err)

	cerrado[20] ^= 1 // alguien toca un bit
	_, err = gcm.Open(nil, nil, cerrado, nil)
	fmt.Println(err != nil)
}
