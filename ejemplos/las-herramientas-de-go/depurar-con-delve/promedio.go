package main

import "fmt"

func promedio(notas []int) int {
	suma := 0
	for i := 1; i < len(notas); i++ {
		suma += notas[i]
	}
	return suma / len(notas)
}

func main() {
	fmt.Println(promedio([]int{10, 20, 30}))
}
