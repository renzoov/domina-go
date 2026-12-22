package main

import (
	"fmt"
	"time"
)

func correo(c chan string) { c <- "correo" }

func llamada(c chan string) {
	time.Sleep(time.Hour)
	c <- "llamada"
}

func main() {
	a, b := make(chan string), make(chan string)
	go correo(a)
	go llamada(b)
	select {
	case m := <-a:
		fmt.Println(m)
	case m := <-b:
		fmt.Println(m)
	}
}
