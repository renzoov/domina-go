package main

import (
	"fmt"
	"sort"
	"strings"
)

func resumen(linea string) string {
	i := strings.Index(linea, ":")
	if i < 0 {
		return "sin nombre"
	}
	nombre, resto := linea[:i], linea[i+1:]
	letras := strings.Split(resto, ",")
	sort.Slice(letras, func(a, b int) bool { return letras[a] < letras[b] })
	puntos := ""
	for i := 0; i < len(letras); i++ {
		puntos += "."
	}
	return nombre + puntos + strings.Join(letras, "")
}

func main() {
	fmt.Println(resumen("grupo:c,a,b"))
	fmt.Println(resumen("nada"))
}
