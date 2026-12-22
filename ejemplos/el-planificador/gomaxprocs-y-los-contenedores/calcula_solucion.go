package main

import (
	"fmt"
	"math"
)

func Procs(nucleos int, limite float64) int {
	if limite == 0 {
		return nucleos
	}
	n := max(2, int(math.Ceil(limite)))
	return min(nucleos, n)
}

func main() {
	fmt.Println(Procs(64, 0), Procs(64, 2.5), Procs(64, 0.5), Procs(1, 0.5), Procs(4, 8))
}
