package main

import "fmt"

func AC(s string) []byte {
	return []byte(s)
}

func DeC(b []byte) string {
	return string(b)
}

func main() {
	fmt.Println(AC("Go"))
	fmt.Printf("%q\n", DeC([]byte{'h', 'o', 'l', 'a', 0, 'x', 'y'}))
	fmt.Printf("%q\n", DeC(AC("ida y vuelta")))
}
