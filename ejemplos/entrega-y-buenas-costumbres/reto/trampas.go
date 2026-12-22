package main

import "fmt"

func main() {
	base := make([]int, 2, 4)
	x := append(base, 7)
	y := append(base, 8)
	fmt.Println(x, y)
}
