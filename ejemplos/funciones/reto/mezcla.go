package main

import "fmt"

func crear() (func(), func() int) {
	n := 0
	return func() { n += 5 }, func() int { return n }
}

func main() {
	sumar, leer := crear()
	sumar()
	sumar()
	fmt.Println(leer())
}
