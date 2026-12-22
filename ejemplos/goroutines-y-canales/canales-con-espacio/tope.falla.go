package main

import "fmt"

func main() {
	c := make(chan string, 2)
	c <- "a"
	c <- "b"
	c <- "c"
	fmt.Println(<-c)
}
