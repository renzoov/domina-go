package main

import (
	"fmt"
	"uuid"
)

func main() {
	id := uuid.New()
	fmt.Println(len(id.String()), "letras,", len(id), "bytes")

	a, b := uuid.NewV7(), uuid.NewV7()
	fmt.Println("¿en orden?", a.Compare(b) < 0)
}
