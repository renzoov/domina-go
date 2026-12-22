package main

import "fmt"

func Elegir(datos map[string]any, campos ...string) (map[string]any, error) {
	return datos, nil
}

func main() {
	libro := map[string]any{"titulo": "Rayuela", "precio": 280, "paginas": 600}
	fmt.Println(Elegir(libro, "titulo", "precio"))
	fmt.Println(Elegir(libro, "color"))
}
