package main

import (
	"cmp"
	"fmt"
	"reflect"
	"strings"
)

type Producto struct {
	Nombre string `db:"nombre_producto"`
	Precio int
}

func main() {
	for f := range reflect.TypeFor[Producto]().Fields() {
		fmt.Print(cmp.Or(f.Tag.Get("db"), strings.ToLower(f.Name)), " ")
	}
}
