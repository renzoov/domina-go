package main

import "fmt"

func main() {
	notas := [3]int{7, 8, 9}
	suma := 0
	for i := 0; i <= len(notas); i++ {
		suma += notas[i]
	}
	fmt.Println(suma)
}
