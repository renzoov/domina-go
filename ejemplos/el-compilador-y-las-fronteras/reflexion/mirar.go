package main

import (
	"fmt"
	"reflect"
)

type Cliente struct {
	Nombre string `json:"nombre"`
	Edad   int    `json:"edad"`
}

func main() {
	v := reflect.ValueOf(Cliente{"Ana", 30})
	for campo, valor := range v.Fields() { // desde Go 1.26
		fmt.Println(campo.Name, campo.Type, valor, campo.Tag.Get("json"))
	}
}
