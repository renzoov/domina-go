package main

import (
	"fmt"
	"time"
)

func main() {
	c := make(chan string, 1)
	go func() {
		time.Sleep(500 * time.Millisecond)
		c <- "respuesta"
	}()
	select {
	case r := <-c:
		fmt.Println(r)
	case <-time.After(50 * time.Millisecond):
		fmt.Println("tardó demasiado")
	}
}
