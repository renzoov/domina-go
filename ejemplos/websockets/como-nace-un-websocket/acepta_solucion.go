package main

import (
	"crypto/sha1"
	"encoding/base64"
	"fmt"
)

const fijo = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func aceptar(clave string) string {
	h := sha1.Sum([]byte(clave + fijo))
	return base64.StdEncoding.EncodeToString(h[:])
}

func main() {
	fmt.Println(aceptar("dGhlIHNhbXBsZSBub25jZQ=="))
}
