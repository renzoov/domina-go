package main

import (
	"fmt"
	"time"
)

func main() {
	var clientes []Cliente
	for i := range 12 {
		clientes = append(clientes, Cliente{Nombre: fmt.Sprint("cliente ", i+1), Productos: 10 + i%3*10})
	}

	for _, cajas := range []int{1, 2, 4} {
		inicio := time.Now()
		r := Atender(clientes, cajas, nil) // con nil, la tienda no cierra
		ms := time.Since(inicio).Milliseconds()
		fmt.Printf("Con %d: %d clientes y %d productos en %d ms\n", cajas, r.Clientes, r.Productos, ms)
	}

	cierre := make(chan struct{})
	time.AfterFunc(150*time.Millisecond, func() { close(cierre) })
	r := Atender(clientes, 1, cierre)
	fmt.Println("Si se cierra antes, algunos se quedan sin atender:", r.Clientes < len(clientes))
}
