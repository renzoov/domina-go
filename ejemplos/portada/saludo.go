package main

import "fmt"

func saludar(ch chan string) {
	ch <- "Hola"
}

func main() {
	ch := make(chan string)
	go saludar(ch)
	mensaje := <-ch
	fmt.Println(mensaje)
}
