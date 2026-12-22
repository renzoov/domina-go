package main

import "fmt"

func contador() func() int {
	n := 0
	return func() int {
		n++
		return n
	}
}

func main() {
	a := contador()
	a()
	a()
	fmt.Println(a())
}
