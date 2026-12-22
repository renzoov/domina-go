package main

import (
	"fmt"
	"time"
)

func ana(c chan int) {
	c <- 1
}

func main() {
	c := make(chan int, 2)
	go ana(c)
	time.Sleep(time.Second)
	c <- 2
	fmt.Println("dentro hay", len(c))
}
