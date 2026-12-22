package main

import (
	"fmt"
	"unsafe"
)

func main() {
	b := []byte("hola")
	s := unsafe.String(&b[0], len(b))
	fmt.Println(s)
	b[0] = 'c'
	fmt.Println(s)
}
