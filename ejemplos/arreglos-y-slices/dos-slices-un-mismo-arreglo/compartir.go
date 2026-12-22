package main

import "fmt"

func main() {
	notas := []int{5, 6, 7, 8}
	primeras := notas[:2]

	primeras[0] = 10
	fmt.Println(notas)
}
