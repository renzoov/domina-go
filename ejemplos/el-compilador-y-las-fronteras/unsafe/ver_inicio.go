package main

import "fmt"

func Bytes(ns []uint32) []byte {
	return nil
}

func main() {
	ns := []uint32{1, 258}
	b := Bytes(ns)
	fmt.Println(b)
	b[0] = 9
	fmt.Println(ns[0], Bytes(nil) == nil)
}
