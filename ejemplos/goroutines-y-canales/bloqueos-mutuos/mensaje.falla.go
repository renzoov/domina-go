package main

import "fmt"

func main() {
	c := make(chan int)
	fmt.Println("antes")
	<-c
	fmt.Println("después")
}
