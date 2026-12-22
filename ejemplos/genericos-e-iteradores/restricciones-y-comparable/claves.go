package main

import "fmt"

func contar[K comparable](lista []K) map[K]int {
	veces := map[K]int{}
	for _, k := range lista {
		veces[k]++
	}
	return veces
}

func main() {
	fmt.Println(contar([]string{"a", "b", "a"}))
	fmt.Println(contar([]bool{true, true}))
}
