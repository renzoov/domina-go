package main

import "fmt"

var impuesto = calcula()

func calcula() int {
	fmt.Println("1. variable")
	return 18
}

func init() {
	fmt.Println("2. init")
}

func main() {
	fmt.Println("3. main", impuesto)
}
