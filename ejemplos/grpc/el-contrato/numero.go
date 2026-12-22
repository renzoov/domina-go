package main

import "fmt"

func main() {
	campos := []struct {
		nombre string
		numero int
	}{
		{"id", 1},
		{"nombre", 2},
		{"precio", 2},
		{"etiquetas", 4},
	}
	fmt.Println(len(campos))
}
