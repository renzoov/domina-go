package main

import "fmt"

func Mayusculas(dst []byte, s string) []byte {
	b := make([]byte, 0, len(s))
	return b
}

func main() {
	buf := make([]byte, 0, 64)
	for _, s := range []string{"hola", "go"} {
		buf = Mayusculas(buf[:0], s)
		fmt.Println(string(buf))
	}
	fmt.Println(cap(buf))
}
