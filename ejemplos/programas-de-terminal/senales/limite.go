package main

import (
	"fmt"
	"time"
)

func cerrar(guardar func()) string {
	hecho := make(chan struct{})
	go func() { guardar(); close(hecho) }()
	select {
	case <-hecho:
		return "guardado"
	case <-time.After(100 * time.Millisecond):
		return "no dio tiempo"
	}
}

func main() {
	fmt.Println(cerrar(func() {}))
	fmt.Println(cerrar(func() { time.Sleep(time.Minute) }))
}
