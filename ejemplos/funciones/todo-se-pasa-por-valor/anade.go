package main

import "fmt"

func anadir(l []int) {
	l = append(l, 3)
	fmt.Println("dentro:", l)
}

func main() {
	l := []int{1, 2}
	anadir(l)
	fmt.Println("fuera: ", l)
}
