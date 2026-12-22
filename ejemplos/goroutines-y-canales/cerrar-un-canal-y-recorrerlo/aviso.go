package main

import "fmt"

func main() {
	c := make(chan string, 1)
	c <- "último"
	close(c)
	for range 2 {
		v, ok := <-c
		fmt.Printf("%q %t\n", v, ok)
	}
}
