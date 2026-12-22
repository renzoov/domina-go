package main

import "fmt"

func main() {
	b := append([]byte(nil), make([]byte, 33)...)
	fmt.Println(len(b), cap(b))
}
