package main

import "fmt"

func main() {
	original := []string{"a", "b", "c"}
	copia := original
	copia[0] = "X"
	fmt.Println(original, copia)
}
