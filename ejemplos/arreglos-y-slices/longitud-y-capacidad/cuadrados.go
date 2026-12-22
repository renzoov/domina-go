package main

import "fmt"

func main() {
	n := 5
	cuadrados := make([]int, 0, n)
	for i := range n {
		cuadrados = append(cuadrados, i*i)
	}
	fmt.Println(cuadrados)
}
