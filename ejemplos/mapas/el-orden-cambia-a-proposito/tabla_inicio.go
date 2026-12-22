package main

import "fmt"

func main() {
	precios := map[string]int{"pan": 120, "jugo": 275, "café": 350}

	for nombre, p := range precios {
		fmt.Println(nombre, p)
	}
}
