package main

import (
	"fmt"
	"reflect"
)

type Cliente struct{ Nombre string }

func main() {
	c := Cliente{"Ana"}
	fmt.Println(reflect.ValueOf(c).Field(0).CanSet())

	campo := reflect.ValueOf(&c).Elem().FieldByName("Nombre")
	campo.SetString("Leo")
	fmt.Println(campo.CanSet(), c.Nombre)
}
