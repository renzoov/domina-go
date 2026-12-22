package main

import "fmt"

func main() {
	llegan := []string{"ana", "beto", "ana"}
	vistos := map[string]bool{}
	for _, nombre := range llegan {
		if vistos[nombre] {
			fmt.Println(nombre, "ya estaba")
			continue
		}
		vistos[nombre] = true
	}
	fmt.Println(len(vistos), "personas")
}
