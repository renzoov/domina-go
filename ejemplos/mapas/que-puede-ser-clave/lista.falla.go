package main

import "fmt"

func main() {
	rutas := map[string]int{"a": 1}
	fmt.Println(rutas["a"])
	grupos := map[[]string]int{}
	fmt.Println(len(grupos))
}
