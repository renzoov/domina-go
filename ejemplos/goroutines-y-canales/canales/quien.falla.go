package main

import "fmt"

func ana(c chan string) {
	c <- "hola"
}

func beto(c chan string) {
	fmt.Println(<-c)
}

func main() {
	saludos := make(chan string)
	avisos := make(chan string)
	go ana(saludos)
	go beto(avisos)
	fmt.Println(<-saludos)
	<-avisos
}
