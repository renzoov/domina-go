package main

import "fmt"

func main() {
	n := []int{10, 20, 30}
	p := &n[1]
	*p++
	fmt.Println(n)
}
