package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
)

func main() {
	firma := func(clave, texto string) []byte {
		h := hmac.New(sha256.New, []byte(clave))
		h.Write([]byte(texto))
		return h.Sum(nil)
	}
	buena := firma("secreto", "total=250")
	fmt.Println(hmac.Equal(buena, firma("secreto", "total=250")))
	fmt.Println(hmac.Equal(buena, firma("secreto", "total=1")))
}
