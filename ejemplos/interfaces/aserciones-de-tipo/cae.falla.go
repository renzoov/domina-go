package main

import "fmt"

func main() {
	var x any = 7
	n := x.(int)
	fmt.Println(n + 1)
	s := x.(string)
	fmt.Println(s)
}
