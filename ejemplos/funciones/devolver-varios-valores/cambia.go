package main

import "fmt"

func alReves(a, b string) (string, string) {
	return b, a
}

func main() {
	x, y := alReves("uno", "dos")
	fmt.Println(x, y)
}
