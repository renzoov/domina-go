package main

import "fmt"

func Mayusculas(dst []byte, s string) []byte {
	for i := range len(s) {
		c := s[i]
		if c >= 'a' && c <= 'z' {
			c -= 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

func main() {
	buf := make([]byte, 0, 64)
	for _, s := range []string{"hola", "go"} {
		buf = Mayusculas(buf[:0], s)
		fmt.Println(string(buf))
	}
	fmt.Println(cap(buf))
}
