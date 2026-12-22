package main

import "fmt"

func main() {
	var x any = 42
	fmt.Printf("%T ", x)
	x = "hola"
	fmt.Printf("%T\n", x)
}
