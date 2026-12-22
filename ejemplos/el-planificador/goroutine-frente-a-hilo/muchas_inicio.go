package main

import (
	"fmt"
	"sync/atomic"
)

func Contar(n int) int64 {
	var total atomic.Int64
	return total.Load()
}

func main() {
	fmt.Println(Contar(10_000))
}
