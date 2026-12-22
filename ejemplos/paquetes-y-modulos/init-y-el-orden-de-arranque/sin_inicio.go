package main

import "fmt"

var catalogo map[string]int

func init() {
	catalogo = map[string]int{"pan": 2, "té": 5}
}

func main() {
	fmt.Println(catalogo["té"])
}
