package main

import (
	"fmt"
	"strings"
)

func Iniciales(nombre string) string {
	r := ""
	for _, p := range strings.Fields(nombre) {
		r += strings.ToUpper(p[:1])
	}
	return r
}

func ExampleIniciales() {
	fmt.Println(Iniciales("ana ruiz"))
	// Output: AR
}
