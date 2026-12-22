package main

import "fmt"

type Venta struct {
	Producto string
	Unidades int
}

func main() {
	ventas := []Venta{{"pan", 3}, {"café", 5}, {"pan", 4}, {"té", 5}}

	total := map[string]int{}
	// 1. Suma las unidades en total
	// 2. Ordena los nombres por unidades, de mayor a menor
	// 3. Imprime

	fmt.Println(ventas, total)
}
