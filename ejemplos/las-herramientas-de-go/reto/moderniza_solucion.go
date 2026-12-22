package main

import (
	"fmt"
	"slices"
	"strings"
)

func resumen(linea string) string {
	nombre, resto, ok := strings.Cut(linea, ":")
	if !ok {
		return "sin nombre"
	}
	letras := strings.Split(resto, ",")
	slices.Sort(letras)
	puntos := ""
	for range len(letras) {
		puntos += "."
	}
	return nombre + puntos + strings.Join(letras, "")
}

func main() {
	fmt.Println(resumen("grupo:c,a,b"))
	fmt.Println(resumen("nada"))
}
