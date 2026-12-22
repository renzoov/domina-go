package main

import "fmt"

func main() {
	listo := make(chan bool)
	go func() {
		fmt.Println("dentro de la goroutine")
		listo <- true
	}()
	<-listo
	fmt.Println("fin")
}
