package main

import "fmt"

func orden(pedido string) string {
	return " ORDER BY " + pedido // peligroso
}

func main() {
	for _, p := range []string{"precio", "nombre", "precio; DROP TABLE productos"} {
		fmt.Println(orden(p))
	}
}
