package main

import "fmt"

func main() {
	x := 1
	defer fmt.Println("pendiente:", x)
	x = 2
	fmt.Println("ahora:", x)
}
