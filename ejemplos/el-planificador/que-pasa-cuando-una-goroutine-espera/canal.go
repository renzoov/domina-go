package main

import (
	"fmt"
	"time"
)

func main() {
	c, fin := make(chan int), make(chan bool)
	go func() { // lenta
		<-fin
		fmt.Println("lenta termina")
	}()
	go func() { // rapida
		c <- 1
	}()
	fmt.Println(<-c)
	time.Sleep(10 * time.Millisecond)
}
