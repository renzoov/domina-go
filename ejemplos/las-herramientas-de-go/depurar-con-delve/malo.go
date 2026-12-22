package main

import "fmt"

func main() {
	notas := []int{10, 20, 30}
	suma := 0
	for i := 1; i < len(notas); i++ {
		suma += notas[i]
	}
	fmt.Println(suma / len(notas))
}
