package main

import (
	"fmt"
	aleatorio "math/rand/v2"
)

func main() {
	r := aleatorio.New(aleatorio.NewPCG(1, 2))
	fmt.Println(r.IntN(100) < 100)
}
