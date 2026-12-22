package main

import (
	"fmt"
	"math/rand/v2"
)

func clave() string {
	n := rand.IntN(1_000_000)
	return fmt.Sprintf("sesion-%06d", n)
}

func main() {
	fmt.Println(len(clave()))
}
