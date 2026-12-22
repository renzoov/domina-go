package main

import "fmt"

func main() {
	x := 1
	defer func() { fmt.Println("pendiente:", x) }()
	x = 2
}
