package main

import "fmt"

func Elegir(datos map[string]any, campos ...string) (map[string]any, error) {
	r := map[string]any{}
	for _, c := range campos {
		v, ok := datos[c]
		if !ok {
			return nil, fmt.Errorf("no existe el campo %q", c)
		}
		r[c] = v
	}
	return r, nil
}

func main() {
	libro := map[string]any{"titulo": "Rayuela", "precio": 280, "paginas": 600}
	fmt.Println(Elegir(libro, "titulo", "precio"))
	fmt.Println(Elegir(libro, "color"))
}
