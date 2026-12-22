package main

import (
	"fmt"
	"time"
)

func main() {
	datos, salir := make(chan int, 1), make(chan bool)
	datos <- 5
	time.AfterFunc(50*time.Millisecond, func() { close(salir) })
	for {
		select {
		case d := <-datos:
			fmt.Println("dato", d)
		case <-salir:
			fmt.Println("adiós")
			return
		}
	}
}
