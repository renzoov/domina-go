package main

import (
	"fmt"
	"hash/maphash"
)

func main() {
	semilla := maphash.MakeSeed() // distinta en cada programa
	a := maphash.String(semilla, "ana")
	b := maphash.String(semilla, "ana")
	c := maphash.String(semilla, "Ana")
	fmt.Println("misma clave, mismo hash:", a == b)
	fmt.Println("otra clave, otro hash:  ", a != c)
	fmt.Println("la marca cabe en 7 bits:", a&0x7f < 128)
}
