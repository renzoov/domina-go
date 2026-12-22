package main

import "fmt"

func unicos(lista []string) []string {
	vistos := map[string]bool{}
	var salida []string
	for _, x := range lista {
		if !vistos[x] {
			vistos[x] = true
			salida = append(salida, x)
		}
	}
	return salida
}

func main() {
	fmt.Println(unicos([]string{"ana", "beto", "ana", "caro", "beto"}))
}
