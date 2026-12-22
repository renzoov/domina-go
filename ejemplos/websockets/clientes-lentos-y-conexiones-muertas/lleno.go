package main

import "fmt"

func main() {
	c := make(chan int, 2)
	for i := range 4 {
		select {
		case c <- i:
			fmt.Println("entra", i)
		default:
			fmt.Println("lleno", i)
		}
	}
}
