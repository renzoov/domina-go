package main

import "fmt"

func main() {
	stock := map[string]int{"pan": 3, "café": 0, "jugo": 5, "té": 0}

	for nombre, n := range stock {
		if n == 0 {
			delete(stock, nombre)
		}
	}

	fmt.Println(stock)
}
