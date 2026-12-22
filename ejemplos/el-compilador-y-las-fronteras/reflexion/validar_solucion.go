package main

import (
	"fmt"
	"reflect"
)

type Cliente struct {
	Nombre string `obligatorio:"si"`
	Correo string `obligatorio:"si"`
	Nota   string
	Edad   int
}

func Validar(x any) []string {
	var faltan []string
	for campo, valor := range reflect.ValueOf(x).Fields() {
		if campo.Tag.Get("obligatorio") == "si" && valor.Kind() == reflect.String && valor.Len() == 0 {
			faltan = append(faltan, campo.Name)
		}
	}
	return faltan
}

func main() {
	fmt.Println(Validar(Cliente{Nombre: "Ana"}))
	fmt.Println(Validar(struct {
		Calle string `obligatorio:"si"`
	}{}))
}
