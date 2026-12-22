package main

import (
	"fmt"
	"sync/atomic"
)

func main() {
	var ocupado atomic.Bool
	fmt.Println(ocupado.CompareAndSwap(false, true))
	fmt.Println(ocupado.CompareAndSwap(false, true))
}
