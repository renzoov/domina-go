package main

import "fmt"

const fijo = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

func aceptar(clave string) string {
	return clave
}

func main() {
	fmt.Println(aceptar("dGhlIHNhbXBsZSBub25jZQ=="))
}
