package main

import "fmt"

func main() {
	c := make(chan int, 3)
	c <- 5
	c <- 6
	close(c)
	total := 0
	for v := range c {
		total += v
	}
	fmt.Println(total)
}
