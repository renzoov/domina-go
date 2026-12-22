package main

import "fmt"

type Media struct {
	datos [3]int
	n     int
}

func (m *Media) Leer(v int) int {
	m.datos[m.n%3] = v
	m.n++
	hay, suma := min(m.n, 3), 0
	for _, d := range m.datos[:hay] {
		suma += d
	}
	return suma / hay
}

func main() {
	var m Media
	for _, v := range []int{20, 26, 23, 50, 23} {
		fmt.Print(m.Leer(v), " ")
	}
	fmt.Println()
}
