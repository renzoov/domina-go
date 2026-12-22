package main

import "fmt"

func PorPagina(dirs []int) (orden []int, cuantos map[int]int) {
	cuantos = map[int]int{}
	for _, d := range dirs {
		p := d / 8192
		if cuantos[p] == 0 {
			orden = append(orden, p)
		}
		cuantos[p]++
	}
	return orden, cuantos
}

func main() {
	orden, n := PorPagina([]int{100, 9000, 164, 20000, 9048, 228})
	for _, p := range orden {
		fmt.Println("página", p, "→", n[p])
	}
}
