package main

import (
	"fmt"
	"time"
)

func servicio(c chan string) {
	time.Sleep(5 * time.Second)
	c <- "datos"
}

func main() {
	c := make(chan string, 1)
	go servicio(c)
	select {
	case r := <-c:
		fmt.Println(r)
	case <-time.After(time.Second):
		fmt.Println("me rindo")
	}
}
