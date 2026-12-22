package main

import "fmt"

func main() {
	c := make(chan int, 3)
	c <- 10
	c <- 20
	fmt.Println(len(c), cap(c))
	fmt.Println(<-c)
}
