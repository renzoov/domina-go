package main

import (
	"bytes"
	"fmt"
)

func AC(s string) []byte {
	return append([]byte(s), 0)
}

func DeC(b []byte) string {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		b = b[:i]
	}
	return string(b)
}

func main() {
	fmt.Println(AC("Go"))
	fmt.Printf("%q\n", DeC([]byte{'h', 'o', 'l', 'a', 0, 'x', 'y'}))
	fmt.Printf("%q\n", DeC(AC("ida y vuelta")))
}
