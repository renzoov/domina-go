package main

import "fmt"

func main() {
	n := 20
	vueltas := 0
	for n > 1 {
		n = n / 2
		vueltas++
	}
	fmt.Println(vueltas)
}
