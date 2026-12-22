package main

import "fmt"

func Repetidos(archivos map[string]string) [][]string {
	return nil
}

func main() {
	fmt.Println(Repetidos(map[string]string{
		"a.jpg": "gato", "copia.jpg": "gato", "b.jpg": "perro", "z/a.jpg": "gato",
	}))
}
