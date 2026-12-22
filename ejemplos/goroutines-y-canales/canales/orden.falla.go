package main

import "fmt"

func main() {
	canal := make(chan string)
	canal <- "hola"
	go func() {
		fmt.Println(<-canal)
	}()
}
