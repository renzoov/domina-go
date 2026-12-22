package main

import "fmt"

func precio(edad int) int {
	if edad < 6 {
		return 0
	}
	if edad < 18 {
		return 50
	}
	return 100
}

func main() {
	fmt.Println(precio(4), precio(12), precio(30))
}
