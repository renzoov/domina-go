package main

import "fmt"

var total = suma(base, 5)
var base = 10

func suma(a, b int) int {
	fmt.Println("sumo", a, b)
	return a + b
}

func init() { total *= 2 }

func main() { fmt.Println(total) }
