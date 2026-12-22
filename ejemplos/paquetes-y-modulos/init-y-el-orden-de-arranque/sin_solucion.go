package main

import "fmt"

func nuevoCatalogo() map[string]int {
	return map[string]int{"pan": 2, "té": 5}
}

func main() {
	catalogo := nuevoCatalogo()
	fmt.Println(catalogo["té"])
}
