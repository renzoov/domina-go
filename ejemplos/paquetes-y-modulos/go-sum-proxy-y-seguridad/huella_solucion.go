package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func coincide(contenido, huella string) bool {
	suma := sha256.Sum256([]byte(contenido))
	return hex.EncodeToString(suma[:]) == huella
}

func main() {
	buena := "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	fmt.Println(coincide("hello", buena))
	fmt.Println(coincide("hellO", buena))
}
