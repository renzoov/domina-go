package main

import "fmt"

func main() {
	pedidos := []Pedido{{"Ana", 25}, {"Beto", 900}, {"", 40}, {"Caro", -3}}
	Ordenar(pedidos)
	for _, aviso := range Avisos(Clientes(Caros(pedidos, 20))) {
		fmt.Println(aviso())
	}
	for i, p := range pedidos {
		if err := Revisar(i+1, p); err != nil {
			fmt.Printf("%v. %s.\n", err, Explicar(err))
		}
	}
	fmt.Print(Ficha(map[string]interface{}{"pedidos": len(pedidos), "descuento": Descuento(900)}))
}
