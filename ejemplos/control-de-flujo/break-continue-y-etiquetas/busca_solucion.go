package main

import "fmt"

func main() {
	numeros := []int{4, 9, -2, 7, -5}
	for _, n := range numeros {
		if n < 0 {
			fmt.Println("Encontrado:", n)
			break
		}
	}
}
