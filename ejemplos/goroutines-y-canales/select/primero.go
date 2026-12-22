package main

import (
	"fmt"
	"time"
)

func lenta(c chan string)  { time.Sleep(time.Second); c <- "tortuga" }
func rapida(c chan string) { c <- "liebre" }

func main() {
	a, b := make(chan string), make(chan string)
	go lenta(a)
	go rapida(b)
	select {
	case v := <-a:
		fmt.Println("gana", v)
	case v := <-b:
		fmt.Println("gana", v)
	}
}
