package main

import "fmt"

func main() {
	var visitas int
	visitas++
	visitas++
	visitas++

	var saludo string
	saludo += "Hola, "
	saludo += "Lucía"

	fmt.Println(visitas)
	fmt.Println(saludo)
}
