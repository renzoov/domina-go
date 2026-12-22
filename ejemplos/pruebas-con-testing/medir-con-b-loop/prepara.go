package main

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func BenchmarkOrdenar(b *testing.B) {
	original := []int{5, 2, 9, 1, 7}
	for b.Loop() {
		time.Sleep(time.Microsecond)
		copia := slices.Clone(original)
		slices.Sort(copia)
	}
}

func main() {
	fmt.Println("listo")
}
