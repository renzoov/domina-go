package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:4]
	c := b[1:]
	c[0] = 0
	fmt.Println(a, len(c))
}
