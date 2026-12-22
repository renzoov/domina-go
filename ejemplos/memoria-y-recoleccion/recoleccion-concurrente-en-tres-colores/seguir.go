package main

var apunta = map[string][]string{"Pedido": {"Cliente", "Línea"}, "Viejo": {"Foto"}}

func main() {
	grises := []string{"Pedido"}
	for len(grises) > 0 {
		n := grises[0]
		grises = grises[1:]
		grises = append(grises, apunta[n]...)
	}
}
