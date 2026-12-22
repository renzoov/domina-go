package main

import "fmt"

func main() {
	porDefecto := map[string]string{"tema": "oscuro", "idioma": "es"}
	usuario := map[string]string{"tema": "claro"}

	final := porDefecto

	fmt.Println(final)
	fmt.Println(porDefecto)
	_ = usuario
}
