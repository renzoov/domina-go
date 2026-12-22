package main

import (
	"fmt"
	"slices"
)

func main() {
	puntos := []int{40, 95, 62, 88, 71}

	slices.Sort(puntos)
	slices.Reverse(puntos)

	fmt.Println(puntos[:3])
}
