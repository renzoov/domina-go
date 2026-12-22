package main

import "fmt"

type Clave string

func (Clave) String() string { return "***" }

type Config struct {
	Usuario string
	Clave   Clave
}

func main() {
	c := Config{"ana", "s3creta"}
	fmt.Println(c)
	fmt.Printf("%v %s\n", c.Clave, c.Clave)
	fmt.Println(string(c.Clave) == "s3creta")
}
