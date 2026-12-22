package main

import "fmt"

func contar(canal chan int) {
	for i := range 3 {
		canal <- (i + 1) * 10
	}
}

func main() {
	canal := make(chan int)
	go contar(canal)
	for range 3 {
		fmt.Println("recibo", <-canal)
	}
}
