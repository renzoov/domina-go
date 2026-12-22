package main

import "fmt"

func main() {
	var avisos chan string
	go func() { avisos <- "hola" }()
	fmt.Println(<-avisos)
}
