package main

import (
	"fmt"
	"strings"
)

func Contar(muestras []string) (flat, cum map[string]int) {
	flat, cum = map[string]int{}, map[string]int{}
	for _, m := range muestras {
		pila := strings.Fields(m)
		for _, f := range pila {
			cum[f]++
		}
		flat[pila[len(pila)-1]]++
	}
	return flat, cum
}

func main() {
	flat, cum := Contar([]string{
		"main Informe concat memmove",
		"main Informe concat memmove",
		"main Informe concat",
		"main Leer Sscanf",
	})
	for _, f := range []string{"memmove", "concat", "Informe", "main"} {
		fmt.Println(f, flat[f], cum[f])
	}
}
