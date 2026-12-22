package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func main() {
	r := rand.New(rand.NewPCG(1, 2))
	n := r.N(10)
	fmt.Println(n >= 0 && n < 10)
	fmt.Printf("%T\n", r.N(time.Second))
}
