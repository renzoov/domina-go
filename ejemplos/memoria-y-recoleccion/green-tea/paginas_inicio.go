package main

import "fmt"

func PorPagina(dirs []int) (orden []int, cuantos map[int]int) {
	return nil, nil
}

func main() {
	orden, n := PorPagina([]int{100, 9000, 164, 20000, 9048, 228})
	for _, p := range orden {
		fmt.Println("página", p, "→", n[p])
	}
}
