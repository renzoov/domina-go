package main

import "fmt"

func ordenar(paquete string, importa map[string][]string) []string {
	var orden []string
	visto := map[string]bool{}
	var visitar func(p string)
	visitar = func(p string) {
		if visto[p] {
			return
		}
		visto[p] = true
		for _, otro := range importa[p] {
			visitar(otro)
		}
		orden = append(orden, p)
	}
	visitar(paquete)
	return orden
}

func main() {
	fmt.Println(ordenar("main", map[string][]string{
		"main":    {"factura", "correo"},
		"factura": {"precios"},
		"correo":  {"precios"},
	}))
}
