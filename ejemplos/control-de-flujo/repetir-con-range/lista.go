package main

import "fmt"

func main() {
	nombres := []string{"Ana", "Beto", "Caro"}
	for i, nombre := range nombres {
		fmt.Println(i, nombre)
	}
}
