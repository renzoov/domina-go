package main

import "fmt"

func main() {
	n := []int{10, 20, 30}
	for i := range n {
		n[i]++
	}
	fmt.Println(n)
}
