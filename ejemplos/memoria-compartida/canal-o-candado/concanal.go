package main

import "fmt"

func main() {
	sumas, total := make(chan int), make(chan int)
	go func() { // la única que toca n
		n := 0
		for s := range sumas {
			n += s
		}
		total <- n
	}()
	for range 100 {
		sumas <- 1
	}
	close(sumas)
	fmt.Println(<-total)
}
