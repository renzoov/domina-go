package main

import (
	"fmt"
	"slices"
)

func elegir(pedidas [][3]int) [3]int {
	var elegida [3]int
	for _, p := range pedidas {
		if slices.Compare(p[:], elegida[:]) > 0 {
			elegida = p
		}
	}
	return elegida
}

func main() {
	fmt.Println(elegir([][3]int{{1, 2, 0}, {1, 10, 1}, {1, 9, 7}}))
}
