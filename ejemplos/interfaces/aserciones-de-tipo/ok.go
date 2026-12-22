package main

import "fmt"

func main() {
	var x any = "hola"
	n, ok := x.(int)
	fmt.Println(n, ok)
}
