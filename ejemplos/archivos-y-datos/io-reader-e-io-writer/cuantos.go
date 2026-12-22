package main

import (
	"fmt"
	"strings"
)

func main() {
	r := strings.NewReader("hola mundo")
	b := make([]byte, 4)
	n, err := r.Read(b)
	fmt.Println(n, string(b[:n]), err)
}
