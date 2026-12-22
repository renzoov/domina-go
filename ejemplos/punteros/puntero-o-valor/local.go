package main

import "fmt"

type Nota struct{ Texto string }

func crear() *Nota {
	n := Nota{"hola"}
	return &n
}

func main() {
	fmt.Println(crear().Texto)
}
