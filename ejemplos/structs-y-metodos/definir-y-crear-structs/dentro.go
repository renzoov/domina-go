package main

import "fmt"

type Direccion struct {
	Calle  string
	Numero int
}

type Cliente struct {
	Nombre string
	Casa   Direccion
}

func main() {
	c := Cliente{Nombre: "Ana", Casa: Direccion{"Luna", 12}}
	c.Casa.Numero = 14
	fmt.Println(c.Casa.Calle, c.Casa.Numero)
}
