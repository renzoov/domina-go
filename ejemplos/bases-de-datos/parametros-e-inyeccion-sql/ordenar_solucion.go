package main

import "fmt"

func orden(pedido string) string {
	switch pedido {
	case "precio", "nombre":
		return " ORDER BY " + pedido
	}
	return " ORDER BY id"
}

func main() {
	for _, p := range []string{"precio", "nombre", "precio; DROP TABLE productos"} {
		fmt.Println(orden(p))
	}
}
