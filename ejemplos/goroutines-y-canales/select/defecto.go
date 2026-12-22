package main

import "fmt"

func main() {
	c := make(chan int, 1)
	for range 2 {
		select {
		case c <- 1:
			fmt.Println("enviado")
		default:
			fmt.Println("lleno")
		}
	}
}
