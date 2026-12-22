package main

import (
	"fmt"
	"time"
)

type Tienda struct {
	Tarda  time.Duration
	Precio int
}

func (t Tienda) Preguntar() int {
	time.Sleep(t.Tarda)
	return t.Precio
}

func consultar(tiendas []Tienda) (suma, respuestas int) {
	precios := make(chan int, len(tiendas))
	for _, t := range tiendas {
		go func() { precios <- t.Preguntar() }()
	}
	limite := time.After(200 * time.Millisecond)
	for range tiendas {
		select {
		case p := <-precios:
			suma += p
			respuestas++
		case <-limite:
			return suma, respuestas
		}
	}
	return suma, respuestas
}

func main() {
	fmt.Println(consultar([]Tienda{
		{10 * time.Millisecond, 30},
		{20 * time.Millisecond, 25},
		{3 * time.Second, 5},
	}))
}
