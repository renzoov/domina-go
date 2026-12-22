package main

import "fmt"

func main() {
	var compras []string // nil

	fmt.Println("hay", len(compras))
	for _, c := range compras {
		fmt.Println(c) // cero vueltas
	}
	compras = append(compras, "pan")
	fmt.Println(compras)
}
