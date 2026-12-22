package main

import "fmt"

func main() {
	a := "sol"
	b := a
	a = a + "es"
	fmt.Println(a, b)
}
