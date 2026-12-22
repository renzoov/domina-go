package main

import "fmt"

type Media struct {
	datos [3]int
	n     int
}

func (m *Media) Leer(v int) int {
	return v
}

func main() {
	var m Media
	for _, v := range []int{20, 26, 23, 50, 23} {
		fmt.Print(m.Leer(v), " ")
	}
	fmt.Println()
}
