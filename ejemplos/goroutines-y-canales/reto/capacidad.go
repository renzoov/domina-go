package main

import "fmt"

func main() {
	c := make(chan int, 2)
	c <- 1
	c <- 2
	close(c)
	v := <-c
	fmt.Println(v, len(c), cap(c))
	<-c
	v, ok := <-c
	fmt.Println(v, ok)
}
