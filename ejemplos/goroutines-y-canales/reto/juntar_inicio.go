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
	// 1. Lanza una goroutine por tienda que envíe su precio.
	// 2. Recibe hasta tener todos o hasta que pasen 200 ms.
	_ = precios
	return suma, respuestas
}

func main() {
	fmt.Println(consultar([]Tienda{
		{10 * time.Millisecond, 30},
		{20 * time.Millisecond, 25},
		{3 * time.Second, 5},
	}))
}
