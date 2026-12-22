package main

import "fmt"

func sumar(numeros ...int) int {
	total := 0
	for _, n := range numeros {
		total += n
	}
	return total
}

func main() {
	notas := []int{7, 9, 10}
	fmt.Println(sumar(7, 9))
	fmt.Println(sumar(notas))
}
