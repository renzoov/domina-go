package main

import "fmt"

func mayor(a, b int) int {
	if a > b {
		return a
	}
}

func main() {
	fmt.Println(mayor(3, 5))
}
