package main

import "fmt"

func main() {
	datos, salir := make(chan int), make(chan struct{})
	go func() {
		for i := range 3 {
			datos <- i
		}
		close(salir)
	}()
	for {
		select {
		case d := <-datos:
			fmt.Println("dato", d)
		case <-salir:
			fmt.Println("hasta luego")
			return
		}
	}
}
