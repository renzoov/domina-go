package main

import (
	"fmt"
	"unsafe"
)

type A struct {
	X bool
	Y int32
	Z bool
}

type B struct {
	Y    int32
	X, Z bool
}

func main() {
	fmt.Println(unsafe.Sizeof(A{}), unsafe.Sizeof(B{}))
}
