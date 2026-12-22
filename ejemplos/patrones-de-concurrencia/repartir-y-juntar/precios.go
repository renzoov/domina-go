package main

import "fmt"

type Oferta struct {
	Tienda string
	Precio int
}

func main() {
	tiendas := map[string]int{"A": 30, "B": 28, "C": 35}
	ofertas := make(chan Oferta, len(tiendas))
	for t, p := range tiendas {
		go func() { ofertas <- Oferta{t, p} }() // repartir
	}

	mejor := <-ofertas // juntar
	for range len(tiendas) - 1 {
		if o := <-ofertas; o.Precio < mejor.Precio {
			mejor = o
		}
	}
	fmt.Println(mejor)
}
