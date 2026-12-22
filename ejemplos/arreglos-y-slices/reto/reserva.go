package main

import "fmt"

func main() {
	s := make([]int, 2)
	s = append(s, 1)
	t := make([]int, 0, 2)
	t = append(t, 1)
	fmt.Println(len(s), len(t))
}
