package main

import (
	"fmt"
	"time"
)

func main() {
	datos := make(chan int)
	go func() {
		for i := 1; ; i++ {
			time.Sleep(40 * time.Millisecond)
			datos <- i
		}
	}()
	fin := time.After(500 * time.Millisecond)
	recibidos := 0
	for {
		select {
		case <-datos:
			recibidos++
		case <-fin:
			fmt.Println("se acabó el tiempo; ¿llegó algo?", recibidos > 0)
			return
		}
	}
}
