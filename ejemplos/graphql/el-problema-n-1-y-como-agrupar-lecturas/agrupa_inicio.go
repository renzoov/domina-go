package main

import "fmt"

var tabla = map[int]string{3: "Jorge", 7: "Julio"}

func consultar(ids []int) map[int]string { // simula WHERE id IN (…)
	fmt.Println("consulta:", ids)
	r := map[int]string{}
	for _, id := range ids {
		if n, ok := tabla[id]; ok {
			r[id] = n
		}
	}
	return r
}

func autores(ids []int) []string {
	return nil
}

func main() {
	fmt.Println(autores([]int{7, 3, 9, 7}))
}
