package main

import (
	"fmt"
	"unsafe"
)

func Bytes(ns []uint32) []byte {
	if len(ns) == 0 {
		return nil
	}
	return unsafe.Slice((*byte)(unsafe.Pointer(&ns[0])), len(ns)*4)
}

func main() {
	ns := []uint32{1, 258}
	b := Bytes(ns)
	fmt.Println(b)
	b[0] = 9
	fmt.Println(ns[0], Bytes(nil) == nil)
}
