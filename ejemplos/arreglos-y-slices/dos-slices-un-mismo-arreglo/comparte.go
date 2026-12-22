package main

import "fmt"

func main() {
	a := []int{1, 2, 3, 4}
	b := a[1:3]
	b[0] = 99
	fmt.Println(a)
}
