package main

import "fmt"

func main() {
	mensajes := make(chan string, 1)
	revisar := func() {
		select {
		case m := <-mensajes:
			fmt.Println("tengo", m)
		default:
			fmt.Println("nada nuevo")
		}
	}
	revisar()
	mensajes <- "un aviso"
	revisar()
}
