package main

import (
	"fmt"
	"math"
	"unsafe"
)

func main() {
	f := 1.5
	n := *(*uint64)(unsafe.Pointer(&f))
	fmt.Println(n)
	fmt.Println(n == math.Float64bits(f)) // lo mismo, sin peligro
}
