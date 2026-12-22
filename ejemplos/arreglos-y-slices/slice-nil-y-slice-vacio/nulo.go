package main

import "fmt"

func main() {
	var s []int
	fmt.Println(len(s), s == nil)
	s = append(s, 5)
	fmt.Println(s, s == nil)
}
