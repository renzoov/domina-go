package main

import "fmt"

func main() {
	a := [2]string{"x", "y"}
	b := a
	b[0] = "z"
	fmt.Println(a[0], b[0])
}
