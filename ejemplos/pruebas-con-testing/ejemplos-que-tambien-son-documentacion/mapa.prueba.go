package main

import "fmt"

func Example_notas() {
	for nombre, nota := range map[string]int{"ana": 18, "beto": 15} {
		fmt.Println(nombre, nota)
	}
	// Unordered output:
	// beto 15
	// ana 18
}
