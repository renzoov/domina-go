package main

import "fmt"

func main() {
	canal := make(chan int)
	go func() { canal <- 7 * 6 }()
	r := <-canal
	fmt.Println(r)
}
