package main

import "fmt"

func main() {
	x := 1
	if x > 0 {
		x := 50
		x++
		fmt.Println("dentro:", x)
	}
	fmt.Println("fuera:", x)
}
