package main

import "fmt"

type Contrato struct {
	Campos     map[int]string // número → tipo
	Reservados []int
}

func Rompe(antes, ahora Contrato) bool {
	return false
}

func main() {
	v1 := Contrato{Campos: map[int]string{1: "int64", 2: "string"}}
	fmt.Println(Rompe(v1, Contrato{Campos: map[int]string{1: "int64", 2: "string", 3: "bool"}}))
	fmt.Println(Rompe(v1, Contrato{Campos: map[int]string{1: "int64", 2: "int32"}}))
	fmt.Println(Rompe(v1, Contrato{Campos: map[int]string{1: "int64"}}))
	fmt.Println(Rompe(v1, Contrato{Campos: map[int]string{1: "int64"}, Reservados: []int{2}}))
}
