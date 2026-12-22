package main

import "fmt"

func ana(pan, queso chan string) {
	fmt.Println("ana recibe", <-pan)
	queso <- "queso"
}

func main() {
	pan, queso := make(chan string), make(chan string)
	go ana(pan, queso)
	pan <- "pan"
	fmt.Println("main recibe", <-queso)
}
