package main

import (
	"fmt"
	"maps"
)

func main() {
	porDefecto := map[string]string{"tema": "oscuro", "idioma": "es"}
	usuario := map[string]string{"tema": "claro"}

	final := maps.Clone(porDefecto)
	maps.Copy(final, usuario)

	fmt.Println(final)
	fmt.Println(porDefecto)
}
