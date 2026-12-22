package main

import "fmt"

func main() {
	var dato string
	listo := make(chan bool)
	go func() {
		dato = "hola"
		listo <- true
	}()
	<-listo
	fmt.Println(dato)
}
