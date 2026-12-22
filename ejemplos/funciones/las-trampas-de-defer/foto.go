package main

import "fmt"

func main() {
	x := 1
	defer fmt.Println("foto:", x)
	defer func() { fmt.Println("en vivo:", x) }()
	x = 99
	fmt.Println("fin de main")
}
