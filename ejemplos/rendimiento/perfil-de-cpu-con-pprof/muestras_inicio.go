package main

import "fmt"

func Contar(muestras []string) (flat, cum map[string]int) {
	flat, cum = map[string]int{}, map[string]int{}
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
