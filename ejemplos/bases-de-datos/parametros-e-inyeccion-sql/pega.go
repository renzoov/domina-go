package main

import "fmt"

func main() {
	nombre := "x' OR '1'='1"
	consulta := "SELECT * FROM clientes WHERE nombre = '" + nombre + "'"
	fmt.Println(consulta)
}
