package main

import "fmt"

func main() {
	red, salida := make(chan string), make(chan string)
	fin := make(chan bool)
	go func() { // lectora
		for m := range red {
			salida <- "eco: " + m
		}
		close(salida)
	}()
	go func() { // escritora
		for m := range salida {
			fmt.Println(m)
		}
		fin <- true
	}()
	red <- "hola"
	close(red)
	<-fin
}
