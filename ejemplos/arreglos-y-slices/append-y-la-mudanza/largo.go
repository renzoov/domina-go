package main

import "fmt"

func main() {
	a := []int{1, 2, 3}
	b := append(a, 4)
	fmt.Println(len(a), len(b))
}
