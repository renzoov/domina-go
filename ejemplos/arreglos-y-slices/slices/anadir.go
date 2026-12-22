package main

import "fmt"

func main() {
	cola := []string{"Ana"}
	cola = append(cola, "Beto")
	cola = append(cola, "Caro", "Dani")
	fmt.Println(cola, len(cola))
}
